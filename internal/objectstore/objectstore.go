// Package objectstore parle à un object storage compatible S3 — MinIO en
// local (voir docker-compose.yml, service minio), un vrai bucket en
// production le jour où c'est tranché (docs/decisions.md D-012 ; voir aussi
// docs/ci-pipeline.md). Deux usages, un seul client : synchroniser l'archive
// scellée (fp-archive) et, à l'étude seulement, une copie du site généré
// (fp-site) — voir cmd/fpctl/sync.go.
//
// Jamais de dépendance à cet objet dans le chemin de service normal :
// aujourd'hui, le site est servi depuis le disque local (site/) et l'archive
// lue depuis raw/. Ce paquet existe pour évaluer l'alternative, pas pour la
// remplacer sans décision explicite.
package objectstore

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"golang.org/x/sync/errgroup"
)

// Config : les quatre informations nécessaires pour joindre un object
// storage compatible S3. Lue depuis l'environnement (FromEnv) —
// jamais un flag de plus à mémoriser par commande, les mêmes variables
// servent à fpctl provision store, sync archive, sync site et list sources.
type Config struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	UseSSL    bool
}

// FromEnv lit FP_S3_ENDPOINT / FP_S3_ACCESS_KEY / FP_S3_SECRET_KEY /
// FP_S3_USE_SSL, avec les valeurs par défaut du MinIO local de
// docker-compose.yml (identifiants « fpminio » / « fp12345678 », qui ne
// protègent qu'un service qui n'écoute que sur localhost).
func FromEnv() Config {
	cfg := Config{
		Endpoint:  "localhost:9090",
		AccessKey: "fpminio",
		SecretKey: "fp12345678",
	}
	if v := os.Getenv("FP_S3_ENDPOINT"); v != "" {
		cfg.Endpoint = v
	}
	if v := os.Getenv("FP_S3_ACCESS_KEY"); v != "" {
		cfg.AccessKey = v
	}
	if v := os.Getenv("FP_S3_SECRET_KEY"); v != "" {
		cfg.SecretKey = v
	}
	cfg.UseSSL = os.Getenv("FP_S3_USE_SSL") == "1"
	return cfg
}

// Client ouvre une connexion au object storage décrit par cfg.
func Client(cfg Config) (*minio.Client, error) {
	return minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
}

// EnsureBucket crée le bucket s'il n'existe pas déjà — idempotent, pour que
// « sync » puisse toujours être relancé sans provisionnement préalable
// distinct.
func EnsureBucket(ctx context.Context, c *minio.Client, bucket string) error {
	exists, err := c.BucketExists(ctx, bucket)
	if err != nil {
		return err
	}
	if !exists {
		return c.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
	}
	return nil
}

// SyncDir envoie tous les fichiers de localRoot vers bucket, sous une clé
// égale à leur chemin relatif (les séparateurs Windows n'existent pas ici,
// ce projet ne tourne que sous Linux). Ignore un objet déjà présent à la
// même taille : l'archive est immuable et adressée par empreinte
// (internal/archive), un fichier qui n'a pas changé de taille n'a pas
// changé — cette hypothèse serait fausse pour un contenu muable, mais rien
// de ce que ce paquet synchronise ne l'est. Sauf les pages d'un site
// reconstruit : force=true renvoie tout, sans comparer les tailles.
func SyncDir(ctx context.Context, c *minio.Client, bucket, localRoot string, force bool) (sent int, bytes int64, err error) {
	if err := EnsureBucket(ctx, c, bucket); err != nil {
		return 0, 0, err
	}
	type fichier struct {
		path, key string
		size      int64
	}
	var fichiers, derniers []fichier
	err = filepath.WalkDir(localRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(localRoot, path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		f := fichier{path, filepath.ToSlash(rel), info.Size()}
		// revisions.json (written by the thin-JSON prototype, see
		// internal/sitegen/thin_json.go) is the only mutable file: it keeps the same
		// size from one build to the next (ten-character hashes) while its content
		// changes. It is always sent, and last: until it is replaced the server
		// reads the old revision, all of whose objects are still there; once
		// replaced, those of the new one are there too.
		if filepath.Base(f.key) == "revisions.json" {
			derniers = append(derniers, f)
		} else {
			fichiers = append(fichiers, f)
		}
		return nil
	})
	if err != nil {
		return 0, 0, err
	}
	envoyer := func(ctx context.Context, f fichier, toujours bool) (bool, error) {
		if !toujours {
			if existing, err := c.StatObject(ctx, bucket, f.key, minio.StatObjectOptions{}); err == nil && existing.Size == f.size {
				return false, nil // already there, same size: nothing to send again
			}
		}
		fh, err := os.Open(f.path)
		if err != nil {
			return false, err
		}
		defer fh.Close()
		if _, err := c.PutObject(ctx, bucket, f.key, fh, f.size, minio.PutObjectOptions{ContentType: contentType(f.path)}); err != nil {
			return false, fmt.Errorf("%s : %w", f.key, err)
		}
		return true, nil
	}
	// Sixteen uploads in parallel: an object of a few kilobytes is dominated by
	// the round trip, not by the throughput.
	var nSent, nBytes atomic.Int64
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(16)
	for _, f := range fichiers {
		f := f
		g.Go(func() error {
			ok, err := envoyer(gctx, f, force)
			if ok {
				nSent.Add(1)
				nBytes.Add(f.size)
			}
			return err
		})
	}
	if err := g.Wait(); err != nil {
		return int(nSent.Load()), nBytes.Load(), err
	}
	for _, f := range derniers {
		if _, err := envoyer(ctx, f, true); err != nil {
			return int(nSent.Load()), nBytes.Load(), err
		}
		nSent.Add(1)
		nBytes.Add(f.size)
	}
	return int(nSent.Load()), nBytes.Load(), nil
}

// Object : ce qu'il faut à internal/sources pour décrire un document
// archivé, que la source réelle soit un répertoire local ou un bucket — les
// deux mêmes trois champs, jamais plus.
type Object struct {
	Key  string
	Size int64
}

// ListPrefix énumère les objets d'un bucket sous un préfixe — utilisé par
// fpctl list sources quand l'archive vit dans l'object storage plutôt que
// sur disque (voir internal/sources, DocumentsDeSource).
func ListPrefix(ctx context.Context, c *minio.Client, bucket, prefix string) ([]Object, error) {
	var out []Object
	for o := range c.ListObjects(ctx, bucket, minio.ListObjectsOptions{Prefix: prefix, Recursive: true}) {
		if o.Err != nil {
			return nil, o.Err
		}
		out = append(out, Object{Key: o.Key, Size: o.Size})
	}
	return out, nil
}

func contentType(path string) string {
	switch {
	case strings.HasSuffix(path, ".html"):
		return "text/html; charset=utf-8"
	case strings.HasSuffix(path, ".css"):
		return "text/css; charset=utf-8"
	case strings.HasSuffix(path, ".js"):
		return "application/javascript; charset=utf-8"
	case strings.HasSuffix(path, ".json"):
		return "application/json; charset=utf-8"
	case strings.HasSuffix(path, ".xml"):
		return "application/xml; charset=utf-8"
	case strings.HasSuffix(path, ".svg"):
		return "image/svg+xml"
	case strings.HasSuffix(path, ".png"):
		return "image/png"
	case strings.HasSuffix(path, ".pdf"):
		return "application/pdf"
	default:
		return "application/octet-stream"
	}
}

// Writer puts small JSON objects into a bucket under the key the caller chose
// (internal/sitegen.Sink). An object whose content is already there, byte for
// byte, is not sent again: the ETag of a single-part object is the MD5 of its
// content, which is compared before sending.
type Writer struct {
	Client *minio.Client
	Bucket string
}

// Put stores body under key and reports whether it was sent (false: the same
// content was already stored).
func (w Writer) Put(ctx context.Context, key string, body []byte) (bool, error) {
	sum := md5.Sum(body)
	if st, err := w.Client.StatObject(ctx, w.Bucket, key, minio.StatObjectOptions{}); err == nil &&
		strings.Trim(st.ETag, `"`) == hex.EncodeToString(sum[:]) {
		return false, nil
	}
	_, err := w.Client.PutObject(ctx, w.Bucket, key, bytes.NewReader(body), int64(len(body)),
		minio.PutObjectOptions{ContentType: contentType(key)})
	if err != nil {
		return false, fmt.Errorf("%s: %w", key, err)
	}
	return true, nil
}

// Get returns the object stored under key; found is false when there is none.
func (w Writer) Get(ctx context.Context, key string) (body []byte, found bool, err error) {
	o, err := w.Client.GetObject(ctx, w.Bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, false, fmt.Errorf("%s: %w", key, err)
	}
	defer o.Close()
	body, err = io.ReadAll(o)
	if err != nil {
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("%s: %w", key, err)
	}
	return body, true, nil
}
