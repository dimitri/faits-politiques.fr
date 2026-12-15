package archive

// Purge de l'archive : ce qui occupe le disque sans rien prouver.
//
//   - les copies : un fichier que la base ne désigne pas, dont le contenu est
//     exactement celui d'un document scellé présent ;
//   - les téléchargements interrompus (.dl-*) de plus d'un jour ;
//   - sur demande, les versions remplacées : un document dont la même adresse
//     a depuis servi un contenu plus récent, et qu'aucune ligne du corpus ne
//     cite. La ligne et son empreinte restent, seul le fichier part.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PruneOptions struct {
	Apply      bool // sans lui, rien n'est supprimé
	Superseded bool // aussi les versions remplacées et non citées
}

type PruneReport struct {
	Copies, Interrupted, Superseded              int
	CopyBytes, InterruptedBytes, SupersededBytes int64
	Unknown                                      int // ni document ni copie : laissés en place
	UnknownBytes                                 int64
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Prune parcourt l'archive et supprime (avec Apply) ce qui est devenu inutile.
func Prune(ctx context.Context, pool *pgxpool.Pool, root string, opts PruneOptions) (PruneReport, error) {
	var report PruneReport
	keys := map[string]bool{}     // chemins désignés par la base
	sealed := map[string]string{} // empreinte -> chemin scellé
	rows, err := pool.Query(ctx, `SELECT encode(sha256,'hex'), storage_key FROM raw.document WHERE storage_key IS NOT NULL`)
	if err != nil {
		return report, err
	}
	for rows.Next() {
		var sum, key string
		if err := rows.Scan(&sum, &key); err != nil {
			return report, err
		}
		keys[key], sealed[sum] = true, key
	}
	if err := rows.Err(); err != nil {
		return report, err
	}
	// Une base vide ou étrangère ferait passer toute l'archive pour inconnue.
	if len(keys) == 0 {
		return report, fmt.Errorf("aucun document en base : rien n'est purgé")
	}

	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "senat-work" {
				return filepath.SkipDir
			}
			return ctx.Err()
		}
		rel, err := filepath.Rel(root, path)
		if err != nil || keys[filepath.ToSlash(rel)] || !d.Type().IsRegular() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if strings.HasPrefix(d.Name(), ".dl-") {
			if time.Since(info.ModTime()) > 24*time.Hour {
				report.Interrupted++
				report.InterruptedBytes += info.Size()
				if opts.Apply {
					return os.Remove(path)
				}
			}
			return nil
		}
		stem, _, _ := strings.Cut(d.Name(), ".")
		if key, ok := sealed[stem]; ok {
			// Le nom ne suffit pas : on relit le fichier, et l'original doit être là.
			original, err := os.Stat(filepath.Join(root, key))
			if err == nil && original.Size() == info.Size() && !os.SameFile(original, info) {
				sum, err := fileSHA256(path)
				if err != nil {
					return err
				}
				if sum == stem {
					report.Copies++
					report.CopyBytes += info.Size()
					if opts.Apply {
						return os.Remove(path)
					}
					return nil
				}
			}
		}
		report.Unknown++
		report.UnknownBytes += info.Size()
		return nil
	})
	if err != nil || !opts.Superseded {
		return report, err
	}
	return report, pruneSuperseded(ctx, pool, root, opts.Apply, &report)
}

// cited rassemble les documents que désigne une colonne « …document_id ».
func cited(ctx context.Context, pool *pgxpool.Pool) (map[int64]bool, error) {
	rows, err := pool.Query(ctx, `
		SELECT format('SELECT DISTINCT %I::bigint FROM %I.%I WHERE %I IS NOT NULL',
		              c.column_name, c.table_schema, c.table_name, c.column_name)
		  FROM information_schema.columns c
		  JOIN information_schema.tables t USING (table_schema, table_name)
		 WHERE c.column_name LIKE '%document_id' AND t.table_type = 'BASE TABLE'
		   AND c.table_schema NOT IN ('pg_catalog', 'information_schema')
		   AND NOT (c.table_schema = 'raw' AND c.table_name = 'retrieval')`)
	if err != nil {
		return nil, err
	}
	var queries []string
	for rows.Next() {
		var q string
		if err := rows.Scan(&q); err != nil {
			return nil, err
		}
		queries = append(queries, q)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := map[int64]bool{}
	for _, q := range queries {
		ids, err := pool.Query(ctx, q)
		if err != nil {
			return nil, fmt.Errorf("%s : %w", q, err)
		}
		for ids.Next() {
			var id int64
			if err := ids.Scan(&id); err != nil {
				return nil, err
			}
			out[id] = true
		}
		if err := ids.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func pruneSuperseded(ctx context.Context, pool *pgxpool.Pool, root string, apply bool, report *PruneReport) error {
	keep, err := cited(ctx, pool)
	if err != nil {
		return err
	}
	// Remplacé : aucune de ses adresses n'a encore ce document pour dernier contenu.
	rows, err := pool.Query(ctx, `
		WITH latest AS (
			SELECT DISTINCT ON (url) document_id FROM raw.retrieval
			 WHERE document_id IS NOT NULL ORDER BY url, fetched_at DESC
		)
		SELECT d.id, d.storage_key, d.byte_size FROM raw.document d
		 WHERE d.storage_key IS NOT NULL
		   AND EXISTS (SELECT 1 FROM raw.retrieval r WHERE r.document_id = d.id)
		   AND d.id NOT IN (SELECT document_id FROM latest)`)
	if err != nil {
		return err
	}
	type doc struct {
		id, size int64
		key      string
	}
	var docs []doc
	for rows.Next() {
		var x doc
		if err := rows.Scan(&x.id, &x.key, &x.size); err != nil {
			return err
		}
		if !keep[x.id] {
			docs = append(docs, x)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, x := range docs {
		report.Superseded++
		report.SupersededBytes += x.size
		if !apply {
			continue
		}
		if _, err := pool.Exec(ctx, `UPDATE raw.document SET storage_key = NULL WHERE id = $1`, x.id); err != nil {
			return err
		}
		if err := os.Remove(filepath.Join(root, x.key)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}
