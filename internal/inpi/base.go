package inpi

// Chargement en base, par lots, et rapprochement avec les élus du corpus.

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var reSnapshot = regexp.MustCompile(`20\d{6}`)

const (
	sourceRegistry = "registre"
	sourceSearch   = "recherche"
	batchSize      = 2000
)

type loader struct {
	ctx    context.Context
	pool   *pgxpool.Pool
	source string
	asOf   time.Time // instantané du fichier lu
	batch  map[string]Company
	total  int
	next   int // prochain point d'avancement
}

func (l *loader) add(c Company) error {
	l.batch[c.SIREN] = c
	if len(l.batch) >= batchSize {
		return l.flush()
	}
	return nil
}

// flush écrit le lot : les sociétés, leurs personnes, puis leurs fonctions,
// qui remplacent les précédentes. Une fiche du registre n'est jamais écrasée
// par celle, plus pauvre, de l'API de recherche.
func (l *loader) flush() error {
	if len(l.batch) == 0 {
		return nil
	}
	ctx := l.ctx
	tx, err := l.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `
		CREATE TEMP TABLE tmp_entreprise (siren text, denomination text, forme_juridique text, date_creation text) ON COMMIT DROP;
		CREATE TEMP TABLE tmp_mandat (siren text, nom text, prenom text, mois text, usage text, libelle text,
			dirigeante_siren text, dirigeante_nom text, role_code text, qualite text, actif boolean) ON COMMIT DROP`); err != nil {
		return err
	}
	var companies, offices [][]any
	for _, c := range l.batch {
		companies = append(companies, []any{c.SIREN, c.Name, c.LegalForm, c.Created})
		for _, o := range c.Offices {
			row := []any{c.SIREN, nil, nil, nil, nil, nil, nil, nil, o.RoleCode, o.Role, o.Active}
			if p := o.Person; p != nil {
				row[1], row[2], row[3], row[4], row[5] = p.Name, p.FirstName, p.Month, p.UsageName, p.Label
			} else {
				row[6], row[7] = emptyNull(o.CompanySIREN), emptyNull(o.CompanyName)
			}
			offices = append(offices, row)
		}
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"tmp_entreprise"},
		[]string{"siren", "denomination", "forme_juridique", "date_creation"}, pgx.CopyFromRows(companies)); err != nil {
		return err
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"tmp_mandat"}, []string{"siren", "nom", "prenom", "mois", "usage",
		"libelle", "dirigeante_siren", "dirigeante_nom", "role_code", "qualite", "actif"}, pgx.CopyFromRows(offices)); err != nil {
		return err
	}
	for _, q := range []string{
		`CREATE TEMP TABLE tmp_ecrite ON COMMIT DROP AS
		 SELECT siren FROM tmp_entreprise t
		  WHERE NOT EXISTS (SELECT 1 FROM inpi.entreprise e WHERE e.siren = t.siren
		        AND CASE WHEN $1 = 'registre' THEN e.etat_au > $2 ELSE e.source = 'registre' END)`,
		`INSERT INTO inpi.entreprise AS e (siren, denomination, forme_juridique, date_creation, source, etat_au)
		 SELECT siren, nullif(denomination,''), nullif(forme_juridique,''),
		        CASE WHEN date_creation ~ '^\d{4}-\d{2}-\d{2}' THEN left(date_creation,10)::date END, $1, $2
		   FROM tmp_entreprise WHERE siren IN (SELECT siren FROM tmp_ecrite)
		 ON CONFLICT (siren) DO UPDATE SET denomination = excluded.denomination, forme_juridique = excluded.forme_juridique,
		        date_creation = excluded.date_creation, source = excluded.source, etat_au = excluded.etat_au, maj = now()`,
		`INSERT INTO inpi.personne (nom, prenom, mois_naissance, nom_usage, libelle)
		 SELECT DISTINCT ON (nom, prenom, mois) nom, prenom, mois, usage, libelle FROM tmp_mandat
		  WHERE nom IS NOT NULL AND siren IN (SELECT siren FROM tmp_ecrite)
		  ORDER BY nom, prenom, mois, (usage <> '') DESC
		 ON CONFLICT (nom, prenom, mois_naissance) DO UPDATE SET nom_usage = excluded.nom_usage, libelle = excluded.libelle
		  WHERE excluded.nom_usage <> '' AND inpi.personne.nom_usage <> excluded.nom_usage`,
		`DELETE FROM inpi.mandat_social WHERE siren IN (SELECT siren FROM tmp_ecrite)`,
		`INSERT INTO inpi.mandat_social (siren, personne_id, dirigeante_siren, dirigeante_nom, role_code, qualite, actif)
		 SELECT DISTINCT t.siren, p.id, t.dirigeante_siren, t.dirigeante_nom, coalesce(t.role_code,''), nullif(t.qualite,''), t.actif
		   FROM tmp_mandat t LEFT JOIN inpi.personne p ON p.nom = t.nom AND p.prenom = t.prenom AND p.mois_naissance = t.mois
		  WHERE t.siren IN (SELECT siren FROM tmp_ecrite)`,
	} {
		var args []any
		if strings.Contains(q, "$1") {
			args = []any{l.source, l.asOf}
		}
		if _, err := tx.Exec(ctx, q, args...); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	l.total += len(l.batch)
	l.batch = map[string]Company{}
	if l.total >= l.next {
		fmt.Printf("  %d sociétés chargées\n", l.total)
		l.next = l.total + 100_000
	}
	return nil
}

func emptyNull(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// read lit un contenu JSON, au format du registre ou de l'API de recherche.
func (l *loader) read(name string, r io.Reader) error {
	head := make([]byte, 64)
	n, err := io.ReadFull(r, head)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return err
	}
	all := io.MultiReader(bytes.NewReader(head[:n]), r)
	want, read := sourceRegistry, ReadRegistry
	if bytes.HasPrefix(bytes.TrimSpace(head[:n]), []byte(`{"results"`)) {
		want, read = sourceSearch, ReadSearch
	}
	if l.source != want {
		if err := l.flush(); err != nil {
			return err
		}
		l.source = want
	}
	if err := read(all, l.add); err != nil {
		return fmt.Errorf("%s : %w", name, err)
	}
	return nil
}

func (l *loader) file(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	size, err := io.Copy(h, f)
	if err != nil {
		return err
	}
	sum, name := hex.EncodeToString(h.Sum(nil)), filepath.Base(path)
	var seen bool
	if err := l.pool.QueryRow(l.ctx, `SELECT exists(SELECT 1 FROM inpi.fichier WHERE nom = $1 AND sha256 = $2)`,
		name, sum).Scan(&seen); err != nil || seen {
		return err
	}
	before := l.total + len(l.batch)
	// L'état qu'une fiche décrit : la date portée par le nom du fichier du
	// stock, sinon celle de sa réception.
	if err := l.flush(); err != nil {
		return err
	}
	if info, err := f.Stat(); err == nil {
		l.asOf = info.ModTime()
	}
	if m := reSnapshot.FindString(name); m != "" {
		if d, err := time.Parse("20060102", m); err == nil {
			l.asOf = d
		}
	}
	if strings.HasSuffix(name, ".zip") {
		z, err := zip.OpenReader(path)
		if err != nil {
			return fmt.Errorf("%s : %w", name, err)
		}
		defer z.Close()
		for _, entry := range z.File {
			if !strings.HasSuffix(entry.Name, ".json") {
				continue
			}
			// Chaque entrée chargée est notée : une reprise ne la relit pas.
			part, crc := name+"/"+entry.Name, fmt.Sprintf("%08x", entry.CRC32)
			var done bool
			if err := l.pool.QueryRow(l.ctx, `SELECT exists(SELECT 1 FROM inpi.fichier WHERE nom = $1 AND sha256 = $2)`,
				part, crc).Scan(&done); err != nil {
				return err
			}
			if done {
				continue
			}
			r, err := entry.Open()
			if err != nil {
				return err
			}
			start := l.total + len(l.batch)
			err = l.read(part, r)
			r.Close()
			if err != nil {
				return err
			}
			if err := l.flush(); err != nil {
				return err
			}
			if err := l.done(part, int64(entry.UncompressedSize64), crc, l.total-start); err != nil {
				return err
			}
		}
	} else {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return err
		}
		if err := l.read(name, f); err != nil {
			return err
		}
	}
	if err := l.flush(); err != nil {
		return err
	}
	return l.done(name, size, sum, max(l.total-before, 0))
}

func (l *loader) done(name string, size int64, sum string, companies int) error {
	_, err := l.pool.Exec(l.ctx, `INSERT INTO inpi.fichier (nom, taille, sha256, societes) VALUES ($1,$2,$3,$4)
		ON CONFLICT (nom) DO UPDATE SET taille = excluded.taille, sha256 = excluded.sha256, societes = excluded.societes, charge = now()`,
		name, size, sum, max(companies, 0))
	return err
}

// Load charge les fichiers .json, .ndjson et .zip des chemins donnés, sauf
// ceux déjà lus à l'identique, puis rapproche les personnes des élus.
func Load(ctx context.Context, pool *pgxpool.Pool, paths []string) (companies int, links int64, err error) {
	l := &loader{ctx: ctx, pool: pool, source: sourceRegistry, batch: map[string]Company{}}
	for _, root := range paths {
		err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			name := d.Name()
			// Les listes de pièces et les bilans de relevé ne sont pas des fiches.
			if strings.HasSuffix(name, ".pieces.json") || name == "bilan.json" {
				return nil
			}
			switch filepath.Ext(name) {
			case ".json", ".ndjson", ".zip":
				return l.file(p)
			}
			return nil
		})
		if err != nil {
			return l.total, 0, err
		}
	}
	links, err = Link(ctx, pool)
	return l.total, links, err
}

// Link recalcule les rapprochements entre dirigeants et élus.
func Link(ctx context.Context, pool *pgxpool.Pool) (int64, error) {
	const clean = `btrim(regexp_replace(upper(public.unaccent(%s)), '[^A-Z]+', ' ', 'g'))`
	family := fmt.Sprintf(clean, "c.family_name")
	first := "split_part(" + fmt.Sprintf(clean, "c.given_name") + ", ' ', 1)"
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	// Table dérivée, entièrement recalculée.
	if _, err := tx.Exec(ctx, `TRUNCATE inpi.lien_elu`); err != nil {
		return 0, err
	}
	tag, err := tx.Exec(ctx, `
		WITH elu AS MATERIALIZED (
			SELECT c.id, to_char(c.birth_date, 'YYYY-MM') AS mois, `+family+` AS nom, `+first+` AS prenom
			  FROM core.person c
			 WHERE to_char(c.birth_date, 'YYYY-MM') IN (SELECT mois_naissance FROM inpi.personne)
			   AND EXISTS (SELECT 1 FROM core.mandate m WHERE m.person_id = c.id)
		)
		INSERT INTO inpi.lien_elu (personne_id, person_id)
		SELECT p.id, e.id FROM inpi.personne p JOIN elu e ON e.mois = p.mois_naissance AND e.prenom = p.prenom AND e.nom = p.nom
		UNION
		SELECT p.id, e.id FROM inpi.personne p JOIN elu e ON e.mois = p.mois_naissance AND e.prenom = p.prenom AND e.nom = p.nom_usage
		 WHERE p.nom_usage <> ''`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), tx.Commit(ctx)
}
