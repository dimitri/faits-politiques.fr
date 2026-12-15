package inpi

// Les actes déposés sont des PDF, le plus souvent des images numérisées : la
// couche texte est reprise quand elle existe, sinon la page passe à l'OCR
// (pdftoppm puis tesseract, à installer sur la machine).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"
)

// seuilTexte : en deçà de ce nombre de lettres et de chiffres, la page est
// tenue pour une image. Une couche texte ne porte souvent que le tampon de
// certification du greffe.
const seuilTexte = 400

type pageLue struct {
	methode   string
	confiance *float32
	texte     string
}

// ActesLus résume une lecture.
type ActesLus struct {
	Actes, DejaLus, Pages, PagesOCR int
}

// ReadActes lit les PDF de racine/<siren>/ et garde leur texte en base. Un
// acte déjà lu (même contenu) n'est pas relu.
func ReadActes(ctx context.Context, pool *pgxpool.Pool, racine string, sirens []string, workers int) (ActesLus, error) {
	var bilan ActesLus
	for _, outil := range []string{"pdfinfo", "pdftotext", "pdftoppm", "tesseract"} {
		if _, err := exec.LookPath(outil); err != nil {
			return bilan, fmt.Errorf("%s est introuvable (paquets poppler-utils, tesseract-ocr, tesseract-ocr-fra)", outil)
		}
	}
	tmp, err := os.MkdirTemp("", "actes-*")
	if err != nil {
		return bilan, err
	}
	defer os.RemoveAll(tmp)
	for _, siren := range sirens {
		fichiers, err := filepath.Glob(filepath.Join(racine, siren, "*.pdf"))
		if err != nil {
			return bilan, err
		}
		if len(fichiers) == 0 {
			return bilan, fmt.Errorf("aucun acte dans %s", filepath.Join(racine, siren))
		}
		sort.Strings(fichiers)
		for n, fichier := range fichiers {
			contenu, err := os.ReadFile(fichier)
			if err != nil {
				return bilan, err
			}
			somme := sha256.Sum256(contenu)
			empreinte := hex.EncodeToString(somme[:])
			id := strings.TrimSuffix(filepath.Base(fichier), ".pdf")
			var connue string
			err = pool.QueryRow(ctx, `SELECT sha256 FROM inpi.acte WHERE id = $1`, id).Scan(&connue)
			if err != nil && err != pgx.ErrNoRows {
				return bilan, err
			}
			if connue == empreinte {
				bilan.DejaLus++
				continue
			}
			nb, err := nombrePages(ctx, fichier)
			if err != nil {
				return bilan, fmt.Errorf("%s : %w", id, err)
			}
			pages := make([]pageLue, nb)
			g, gctx := errgroup.WithContext(ctx)
			g.SetLimit(workers)
			for i := range pages {
				g.Go(func() error {
					p, err := lirePage(gctx, fichier, i+1, filepath.Join(tmp, id+"-"+strconv.Itoa(i+1)))
					if err != nil {
						return fmt.Errorf("%s, page %d : %w", id, i+1, err)
					}
					pages[i] = p
					return nil
				})
			}
			if err := g.Wait(); err != nil {
				return bilan, err
			}
			if err := garder(ctx, pool, id, siren, empreinte, pages); err != nil {
				return bilan, err
			}
			bilan.Actes++
			bilan.Pages += nb
			for _, p := range pages {
				if p.methode == "ocr" {
					bilan.PagesOCR++
				}
			}
			if (n+1)%10 == 0 {
				fmt.Printf("%s : %d/%d actes\n", siren, n+1, len(fichiers))
			}
		}
	}
	return bilan, nil
}

func nombrePages(ctx context.Context, fichier string) (int, error) {
	out, err := exec.CommandContext(ctx, "pdfinfo", fichier).Output()
	if err != nil {
		return 0, fmt.Errorf("pdfinfo : %w", err)
	}
	for _, ligne := range strings.Split(string(out), "\n") {
		if reste, ok := strings.CutPrefix(ligne, "Pages:"); ok {
			return strconv.Atoi(strings.TrimSpace(reste))
		}
	}
	return 0, fmt.Errorf("pdfinfo ne donne pas le nombre de pages")
}

func signes(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			n++
		}
	}
	return n
}

func propre(s string) string {
	return strings.TrimSpace(strings.NewReplacer("\x00", "", "\f", "\n").Replace(strings.ToValidUTF8(s, "")))
}

func lirePage(ctx context.Context, fichier string, page int, base string) (pageLue, error) {
	n := strconv.Itoa(page)
	out, err := exec.CommandContext(ctx, "pdftotext", "-f", n, "-l", n, "-enc", "UTF-8", fichier, "-").Output()
	if err != nil {
		return pageLue{}, fmt.Errorf("pdftotext : %w", err)
	}
	couche := propre(string(out))
	if signes(couche) >= seuilTexte {
		return pageLue{methode: "texte", texte: couche}, nil
	}
	image := exec.CommandContext(ctx, "pdftoppm", "-f", n, "-l", n, "-r", "300", "-gray", "-singlefile", "-png", fichier, base)
	if msg, err := image.CombinedOutput(); err != nil {
		return pageLue{}, fmt.Errorf("pdftoppm : %w : %s", err, msg)
	}
	defer func() {
		for _, ext := range []string{".png", ".txt", ".tsv"} {
			os.Remove(base + ext)
		}
	}()
	ocr := exec.CommandContext(ctx, "tesseract", base+".png", base, "-l", "fra", "--psm", "1", "txt", "tsv")
	// Un fil par processus : le parallélisme est celui des pages.
	ocr.Env = append(os.Environ(), "OMP_THREAD_LIMIT=1")
	if msg, err := ocr.CombinedOutput(); err != nil {
		return pageLue{}, fmt.Errorf("tesseract : %w : %s", err, msg)
	}
	texte, err := os.ReadFile(base + ".txt")
	if err != nil {
		return pageLue{}, err
	}
	tsv, err := os.ReadFile(base + ".tsv")
	if err != nil {
		return pageLue{}, err
	}
	lu := propre(string(texte))
	if signes(lu) < signes(couche) {
		return pageLue{methode: "texte", texte: couche}, nil
	}
	return pageLue{methode: "ocr", texte: lu, confiance: confiance(string(tsv))}, nil
}

// confiance est la moyenne des mots reconnus, d'après la sortie TSV.
func confiance(tsv string) *float32 {
	var somme float64
	var mots int
	for _, ligne := range strings.Split(tsv, "\n") {
		c := strings.Split(ligne, "\t")
		if len(c) < 12 || strings.TrimSpace(c[11]) == "" {
			continue
		}
		v, err := strconv.ParseFloat(c[10], 64)
		if err != nil || v < 0 {
			continue
		}
		somme, mots = somme+v, mots+1
	}
	if mots == 0 {
		return nil
	}
	m := float32(somme / float64(mots))
	return &m
}

func garder(ctx context.Context, pool *pgxpool.Pool, id, siren, empreinte string, pages []pageLue) error {
	var depot *time.Time
	if len(id) >= 10 {
		if d, err := time.Parse("2006-01-02", id[:10]); err == nil {
			depot = &d
		}
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM inpi.acte WHERE id = $1`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO inpi.acte (id, siren, date_depot, pages, sha256) VALUES ($1,$2,$3,$4,$5)`,
		id, siren, depot, len(pages), empreinte); err != nil {
		return err
	}
	for i, p := range pages {
		if _, err := tx.Exec(ctx, `INSERT INTO inpi.acte_page (acte_id, page, methode, confiance, texte) VALUES ($1,$2,$3,$4,$5)`,
			id, i+1, p.methode, p.confiance, p.texte); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
