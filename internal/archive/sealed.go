package archive

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

// ErrEmptyResponse : l'adresse a répondu sans erreur, mais avec un corps vide.
var ErrEmptyResponse = errors.New("réponse vide")

// ErrDocumentRefused: the publisher answered that it will not serve the
// document (403, 404, 410). FetchUsable then reads the last sealed copy.
var ErrDocumentRefused = errors.New("document refused by the publisher")

// FetchUsable télécharge url et, quand l'adresse ne rend plus le document
// attendu — corps vide, ou fichier que usable refuse : page d'accueil, page de
// protection contre les robots, transfert tronqué —, relit la dernière copie
// scellée de cette adresse qui le satisfait. La preuve reste alors un document
// réellement servi par l'adresse, à une date que le chargement affiche. Une
// erreur HTTP reste une erreur : un document déplacé doit se voir.
func (a *Archive) FetchUsable(ctx context.Context, sourceID, runID int64, url, ext string,
	usable func(path string) bool) (*Fetched, error) {
	f, err := a.Fetch(ctx, sourceID, runID, url, ext)
	if err != nil && !errors.Is(err, ErrEmptyResponse) && !errors.Is(err, ErrDocumentRefused) {
		return nil, err
	}
	if err == nil && usable(f.Path) {
		return f, nil
	}
	sealed, date, errSealed := a.lastSealed(ctx, url, usable)
	if errSealed != nil {
		if err != nil {
			errSealed = errors.Join(err, errSealed)
		}
		return nil, fmt.Errorf("%s ne sert plus le document attendu et aucune copie scellée n'est disponible : %w", url, errSealed)
	}
	fmt.Printf("  adresse sans le document attendu, copie scellée du %s relue — %s\n", date, url)
	return sealed, nil
}

// lastSealed rend la plus récente copie scellée d'une adresse qui satisfait
// usable et dont le fichier est toujours présent dans l'archive.
func (a *Archive) lastSealed(ctx context.Context, url string, usable func(path string) bool) (*Fetched, string, error) {
	rows, err := a.Pool.Query(ctx, `
		SELECT d.id, encode(d.sha256,'hex'), d.storage_key,
		       to_char(max(r.fetched_at), 'YYYY-MM-DD')
		  FROM raw.retrieval r JOIN raw.document d ON d.id = r.document_id
		 WHERE r.url = $1
		 GROUP BY d.id
		 ORDER BY max(r.fetched_at) DESC`, url)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	for rows.Next() {
		var f Fetched
		var key, date string
		if err := rows.Scan(&f.DocumentID, &f.SHA256, &key, &date); err != nil {
			return nil, "", err
		}
		f.Path, f.Cached = filepath.Join(a.Root, key), true
		if usable(f.Path) {
			return &f, date, nil
		}
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	return nil, "", fmt.Errorf("aucune copie utilisable dans %s", a.Root)
}

// NonEmptyFile : le fichier existe et contient au moins un octet.
func NonEmptyFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Size() > 0
}

// IsPage reports whether the file can be read as the requested page: it is not
// empty and it is not a maintenance screen. Publishers serve such screens with
// status 200, so only their title gives them away. A page that changed its text
// still passes, so that a changed figure is reported and not hidden behind an
// older copy.
func IsPage(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	head, err := io.ReadAll(io.LimitReader(f, 64<<10))
	if err != nil || len(head) == 0 {
		return false
	}
	return !maintenanceTitle.Match(head)
}

var maintenanceTitle = regexp.MustCompile(`(?i)<title[^>]*>[^<]*site en maintenance[^<]*</title>`)

// IsPDF : le fichier commence comme un PDF et se termine par sa marque de fin ;
// un transfert tronqué n'a pas cette dernière.
func IsPDF(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	header := make([]byte, 5)
	if _, err := io.ReadFull(f, header); err != nil || string(header) != "%PDF-" {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	// La norme tolère quelques octets après la marque de fin.
	tail := make([]byte, min(info.Size(), 4096))
	if _, err := f.ReadAt(tail, info.Size()-int64(len(tail))); err != nil && !errors.Is(err, io.EOF) {
		return false
	}
	return bytes.Contains(tail, []byte("%%EOF"))
}

// Is7z : le fichier porte la signature d'une archive 7z.
func Is7z(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	header := make([]byte, 6)
	_, err = io.ReadFull(f, header)
	return err == nil && string(header) == "7z\xbc\xaf\x27\x1c"
}
