// Package dossiers charge les faits des dossiers documentaires (docs/*.md)
// dans la structure commune de D-066 : contexte, enjeux, cadre, contrôles et
// évaluations, situation chiffrée. Chaque fait porte sa preuve — document
// scellé relu, texte du Journal officiel chargé, ou prise de parole à
// l'Assemblée nationale chargée — et, quand il cite une personne publique, le
// lien vers sa fiche. Les mots suivis dans les débats et les acteurs nommés par
// les dossiers sont chargés avec eux.
package dossiers

import (
	"context"
	"fmt"
	"html"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/faits-politiques/faits-politiques/internal/archive"
	"github.com/jackc/pgx/v5/pgxpool"
)

const ConnectorVersion = "dossiers-v1"

var SourceFactsDossiers = archive.Source{
	Slug: "faits-dossiers", Label: "Faits des dossiers : textes, constats, évaluations et déclarations sourcés",
	Publisher: "Institutions citées fait par fait (Parlement, juridictions, autorités, ministères, Journal officiel) ; " +
		"déclarations de personnes et d'organismes signalées comme telles",
	Tier:        "PRIMARY_OFFICIAL",
	License:     "Documents publics des institutions, cités avec lien et page",
	ReuseClass:  "ATTRIBUTION",
	Attribution: "Sources citées fait par fait (colonne source_url)",
	Cadence:     "au fil des dossiers",
	Notes: "Faits transcrits un par un ; chaque preuve est relue au chargement : la phrase attendue doit figurer " +
		"dans le document scellé, le texte du Journal officiel ou la prise de parole chargée. Qualités : " +
		"ref.qualite_fait. Une prise de parole en séance est toujours DECLARATIF.",
}

// URL des comptes rendus de l'Assemblée chargés (internal/an) : la preuve d'une
// prise de parole est le paragraphe chargé, identifié par son slug.
const urlComptesRendusAN = "https://data.assemblee-nationale.fr/static/openData/repository/17/vp/syceronbrut/syseron.xml.zip"

// Fact : une affirmation d'un dossier et sa preuve. Exactement une preuve
// parmi : Session (prise de parole de Person à l'Assemblée ce jour-là), JO
// (texte du Journal officiel chargé), URL (document scellé) ; PRESSE seul
// dispense de preuve archivée.
type Fact struct {
	ID, Dossier, Section, Theme, Type string
	Date, Author                      string
	Person                            string // slug de core.person : lie la fiche
	Group, Title                      string
	Amount, Nature                    string
	Finding, URL, Page, Quality       string
	JO, JOArticle                     string
	Session                           string
	Expected                          []string
}

// Term : une expression par laquelle un dossier est repéré dans les débats.
type Term struct{ Dossier, Label, Pattern string }

// Mission : une mission budgétaire de l'État suivie par un dossier. Le motif est
// une expression régulière sur core.budget_programme.mission_libelle, parce que
// le libellé change d'un projet de loi de finances à l'autre.
type Mission struct{ Dossier, Label, Pattern string }

var (
	facts    []Fact
	terms    []Term
	missions []Mission
)

func Ingest(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive) error {
	for _, e := range []func(context.Context, *pgxpool.Pool, *archive.Archive) error{IngestFacts, IngestActors} {
		if err := e(ctx, pool, arch); err != nil {
			return err
		}
	}
	return nil
}

func run(ctx context.Context, arch *archive.Archive, src archive.Source,
	f func(srcID, runID int64) (map[string]any, error)) error {
	srcID, err := arch.EnsureSource(ctx, src)
	if err != nil {
		return err
	}
	runID, err := arch.StartRun(ctx, srcID, ConnectorVersion)
	if err != nil {
		return err
	}
	stats, err := f(srcID, runID)
	if err != nil {
		err = fmt.Errorf("%s : %w", src.Slug, err)
		arch.EndRun(ctx, runID, "FAILED", nil, err.Error())
		return err
	}
	arch.EndRun(ctx, runID, "SUCCESS", stats, "")
	fmt.Printf("  %-34s %v\n", src.Slug, stats)
	return nil
}

var (
	reBalises = regexp.MustCompile(`(?s)<script.*?</script>|<style.*?</style>|<[^>]+>`)
	reBlancs  = regexp.MustCompile(`\s+`)
)

// normalize ramène espaces insécables, apostrophes droites ou courbes et
// retours à la ligne à une forme unique : un compte rendu écrit « l’État », un
// texte du JORF « l'Etat », et la phrase attendue doit se retrouver dans les deux.
func normalize(s string) string {
	s = strings.NewReplacer("\u00a0", " ", "\u202f", " ", "\u2009", " ", "\u2019", "'").Replace(s)
	return strings.TrimSpace(reBlancs.ReplaceAllString(s, " "))
}

func textFromHTML(fragment string) string {
	return normalize(html.UnescapeString(reBalises.ReplaceAllString(fragment, " ")))
}

// textFromPDF passe par pdftotext (poppler-utils), comme internal/numerique : le
// projet n'embarque pas de lecteur PDF.
func textFromPDF(ctx context.Context, path string) (string, error) {
	out, err := exec.CommandContext(ctx, "pdftotext", path, "-").Output()
	if err != nil {
		return "", fmt.Errorf("pdftotext (paquet poppler-utils) : %w", err)
	}
	return normalize(string(out)), nil
}

// isPDFFile se fie aux premiers octets, pas à l'extension donnée au fichier.
func isPDFFile(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	header := make([]byte, 5)
	_, err = io.ReadFull(f, header)
	return err == nil && string(header) == "%PDF-"
}

// lastSealedPDF rend la plus récente copie PDF déjà scellée d'une adresse, si
// le fichier est toujours présent dans l'archive.
func lastSealedPDF(ctx context.Context, pool *pgxpool.Pool, root, url string) (*archive.Fetched, string, error) {
	var id int64
	var key, date string
	if err := pool.QueryRow(ctx, `
		SELECT d.id, d.storage_key, to_char(r.fetched_at, 'YYYY-MM-DD')
		  FROM raw.retrieval r JOIN raw.document d ON d.id = r.document_id
		 WHERE r.url = $1 AND d.content_type = 'application/pdf'
		 ORDER BY r.fetched_at DESC LIMIT 1`, url).Scan(&id, &key, &date); err != nil {
		return nil, "", err
	}
	path := filepath.Join(root, key)
	if !isPDFFile(path) {
		return nil, "", fmt.Errorf("fichier absent ou illisible : %s", path)
	}
	return &archive.Fetched{DocumentID: id, Path: path}, date, nil
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func IngestFacts(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive) error {
	return run(ctx, arch, SourceFactsDossiers, func(srcID, runID int64) (map[string]any, error) {
		seen := map[string]bool{}
		for _, f := range facts {
			if seen[f.ID] {
				return nil, fmt.Errorf("fait %s déclaré deux fois", f.ID)
			}
			seen[f.ID] = true
		}
		docs := map[string]int64{}
		docTexts := map[string]string{}
		type proof struct {
			doc, jo, intervention, person any
			url, page                     string
		}
		proofs := map[string]proof{}
		byDossier := map[string]int{}
		for _, f := range facts {
			p := proof{url: f.URL, page: f.Page}
			var text string
			switch {
			case f.Session != "":
				// La prise de parole de la personne ce jour-là qui contient
				// toutes les phrases attendues.
				rows, err := pool.Query(ctx, `SELECT i.slug, i.person_id, i.numero_seance, i.contenu
					FROM core.intervention i JOIN core.person pe ON pe.id = i.person_id
					WHERE pe.slug = $1 AND i.date_seance = $2::date ORDER BY i.ordre`, f.Person, f.Session)
				if err != nil {
					return nil, err
				}
				found := false
				for rows.Next() {
					var slug, contenu string
					var pid int64
					var num *string
					if err := rows.Scan(&slug, &pid, &num, &contenu); err != nil {
						rows.Close()
						return nil, err
					}
					t := normalize(contenu)
					ok := true
					for _, a := range f.Expected {
						if !strings.Contains(t, normalize(a)) {
							ok = false
							break
						}
					}
					if ok && !found {
						found = true
						p.intervention, p.person = slug, pid
						if p.url == "" {
							p.url = urlComptesRendusAN
						}
						if p.page == "" && num != nil {
							p.page = "séance n° " + *num
						}
					}
				}
				rows.Close()
				if !found {
					return nil, fmt.Errorf("%s : aucune prise de parole de %s le %s ne contient les phrases attendues (charger -only=interventions)", f.ID, f.Person, f.Session)
				}
				proofs[f.ID] = p
				byDossier[f.Dossier]++
				continue
			case f.JO != "":
				q := `SELECT coalesce(titre_complet, titre, '') FROM jo.texte WHERE id = $1`
				args := []any{f.JO}
				if f.JOArticle != "" {
					q = `SELECT coalesce(string_agg(contenu, ' '), '') FROM jo.bloc WHERE texte_id = $1 AND article_num = $2`
					args = append(args, f.JOArticle)
				}
				if err := pool.QueryRow(ctx, q, args...).Scan(&text); err != nil {
					return nil, fmt.Errorf("%s : texte %s absent du corpus JORF (charger -only=jorf-complet) : %w", f.ID, f.JO, err)
				}
				text = textFromHTML(text)
				p.jo = f.JO
				if p.url == "" {
					p.url = "https://www.legifrance.gouv.fr/jorf/id/" + f.JO
				}
			case f.Quality == "PRESSE":
			default:
				if f.URL == "" {
					return nil, fmt.Errorf("%s : ni séance, ni texte du JORF, ni document", f.ID)
				}
				if _, ok := docs[f.URL]; !ok {
					ext := ".html"
					if strings.HasSuffix(f.URL, ".pdf") {
						ext = ".pdf"
					}
					d, err := arch.Fetch(ctx, srcID, runID, f.URL, ext)
					if err != nil {
						return nil, fmt.Errorf("%s : %w", f.ID, err)
					}
					// Un document retiré de son adresse peut être remplacé par
					// une page d'accueil servie avec un code 200 : la preuve est
					// alors la dernière copie PDF scellée de cette adresse, et
					// le chargement le dit.
					if ext == ".pdf" && !isPDFFile(d.Path) {
						sealed, date, err := lastSealedPDF(ctx, pool, arch.Root, f.URL)
						if err != nil {
							return nil, fmt.Errorf("%s : %s ne sert plus de PDF et aucune copie scellée n'est disponible : %w", f.ID, f.URL, err)
						}
						fmt.Printf("  %s : adresse sans PDF, copie scellée du %s relue — %s\n", f.ID, date, f.URL)
						d = sealed
					}
					docs[f.URL] = d.DocumentID
					// Certains registres officiels (le registre public du Conseil de
					// l'UE, par exemple) servent un PDF sans extension .pdf dans
					// l'URL — se fier à la suite d'octets réelle plutôt qu'au seul
					// nom, pour ne pas lire un PDF comme du HTML.
					header := make([]byte, 5)
					headerFile, err := os.Open(d.Path)
					if err != nil {
						return nil, err
					}
					_, err = io.ReadFull(headerFile, header)
					headerFile.Close()
					isPDF := ext == ".pdf" || (err == nil && string(header) == "%PDF-")
					if isPDF {
						if docTexts[f.URL], err = textFromPDF(ctx, d.Path); err != nil {
							return nil, fmt.Errorf("%s : %s : %w", f.ID, f.URL, err)
						}
					} else {
						b, err := os.ReadFile(d.Path)
						if err != nil {
							return nil, err
						}
						docTexts[f.URL] = textFromHTML(string(b))
					}
				}
				text = docTexts[f.URL]
				p.doc = docs[f.URL]
			}
			for _, a := range f.Expected {
				if !strings.Contains(text, normalize(a)) {
					return nil, fmt.Errorf("%s : « %s » absent de %s", f.ID, a, p.url)
				}
			}
			if f.Person != "" {
				var pid int64
				if err := pool.QueryRow(ctx, `SELECT id FROM core.person WHERE slug = $1`, f.Person).Scan(&pid); err != nil {
					return nil, fmt.Errorf("%s : personne %s inconnue : %w", f.ID, f.Person, err)
				}
				p.person = pid
			}
			proofs[f.ID] = p
			byDossier[f.Dossier]++
		}

		tx, err := pool.Begin(ctx)
		if err != nil {
			return nil, err
		}
		defer tx.Rollback(ctx)
		if _, err := tx.Exec(ctx, `DELETE FROM ref.fait_dossier`); err != nil {
			return nil, err
		}
		for _, f := range facts {
			p := proofs[f.ID]
			if _, err := tx.Exec(ctx, `INSERT INTO ref.fait_dossier
				(id, dossier, section, theme, type, date_fait, auteur, person_id, groupe, intitule, montant_eur, nature_montant,
				 constat, source_url, page, qualite, source_id, document_id, jo_texte_id, intervention_slug)
				VALUES ($1,$2,$3,$4,$5,$6::date,$7,$8,$9,$10,$11::numeric,$12,$13,$14,$15,$16,$17,$18,$19,$20)`,
				f.ID, f.Dossier, f.Section, nullable(f.Theme), f.Type, nullable(f.Date), f.Author, p.person, nullable(f.Group), f.Title,
				nullable(f.Amount), nullable(f.Nature), f.Finding, p.url, nullable(p.page), f.Quality, srcID, p.doc, p.jo, p.intervention); err != nil {
				return nil, fmt.Errorf("%s : %w", f.ID, err)
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM ref.dossier_terme`); err != nil {
			return nil, err
		}
		for _, t := range terms {
			if _, err := tx.Exec(ctx, `INSERT INTO ref.dossier_terme (dossier, libelle, motif) VALUES ($1,$2,$3)`,
				t.Dossier, t.Label, t.Pattern); err != nil {
				return nil, fmt.Errorf("terme %s/%s : %w", t.Dossier, t.Label, err)
			}
		}
		// Une mission déclarée qui ne correspond à aucune ligne du budget chargé
		// laisserait un tableau vide sans le dire : c'est une erreur de chargement.
		if _, err := tx.Exec(ctx, `DELETE FROM ref.dossier_mission`); err != nil {
			return nil, err
		}
		for _, m := range missions {
			var n int
			if err := tx.QueryRow(ctx, `SELECT count(DISTINCT mission_libelle) FROM core.budget_programme WHERE mission_libelle ~ $1`, m.Pattern).Scan(&n); err != nil {
				return nil, fmt.Errorf("mission %s/%s : %w", m.Dossier, m.Label, err)
			}
			if n == 0 {
				return nil, fmt.Errorf("mission %s/%s : aucune ligne de core.budget_programme ne correspond à %q (charger -only=budget)", m.Dossier, m.Label, m.Pattern)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO ref.dossier_mission (dossier, libelle, motif) VALUES ($1,$2,$3)`,
				m.Dossier, m.Label, m.Pattern); err != nil {
				return nil, fmt.Errorf("mission %s/%s : %w", m.Dossier, m.Label, err)
			}
		}
		stats := map[string]any{"facts": len(facts), "documents": len(docs), "terms": len(terms), "missions": len(missions)}
		for d, n := range byDossier {
			stats[d] = n
		}
		return stats, tx.Commit(ctx)
	})
}
