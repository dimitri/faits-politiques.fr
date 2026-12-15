package hatvp

// Le répertoire des représentants d'intérêts : qui déclare agir auprès des
// responsables publics, pour qui, avec quels moyens et sur quels sujets.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/faits-politiques/faits-politiques/internal/archive"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const RepertoireURL = "https://www.hatvp.fr/agora/opendata/agora_repertoire_opendata.json"

var SourceRepertoire = archive.Source{
	Slug: "hatvp-repertoire", Label: "HATVP — répertoire des représentants d'intérêts",
	Publisher:   "Haute Autorité pour la transparence de la vie publique",
	Tier:        "PRIMARY_OFFICIAL",
	License:     "Licence Ouverte",
	ReuseClass:  "OPEN",
	Attribution: "Source : HATVP, répertoire des représentants d'intérêts",
	Cadence:     "quotidienne",
	Notes: "Déclarations des organisations elles-mêmes. Les dépenses et le chiffre d'affaires sont " +
		"publiés en tranches. Les responsables publics visés sont désignés par catégorie, jamais " +
		"nommément. Une organisation absente du répertoire n'a rien déclaré, ce qui ne prouve pas " +
		"qu'elle n'agit pas.",
}

type repPublication struct {
	TypeIdentifiant string `json:"typeIdentifiantNational"`
	Identifiant     string `json:"identifiantNational"`
	Denomination    string `json:"denomination"`
	Categorie       struct {
		Code, Label string
	} `json:"categorieOrganisation"`
	Ville               string      `json:"ville"`
	Pays                string      `json:"pays"`
	PremierePublication string      `json:"datePremierePublication"`
	Dirigeants          []repPerson `json:"dirigeants"`
	Collaborateurs      []repPerson `json:"collaborateurs"`
	Clients             []repClient `json:"clients"`
	Activites           repSecteurs `json:"activites"`
	Exercices           []struct {
		Publication repExercice `json:"publicationCourante"`
	} `json:"exercices"`
}

type repPerson struct{ Civilite, Nom, Prenom, Fonction string }

type repClient struct {
	Denomination string `json:"denomination"`
	Identifiant  string `json:"identifiantNational"`
	Ancien       bool   `json:"ancienClient"`
}

type repLabel struct{ Label string }

type repSecteurs struct {
	Secteurs []repLabel `json:"listSecteursActivites"`
	Niveaux  []repLabel `json:"listNiveauIntervention"`
}

type repExercice struct {
	ExerciceID      int64    `json:"exerciceId"`
	Debut           string   `json:"dateDebut"`
	Fin             string   `json:"dateFin"`
	MontantDepense  string   `json:"montantDepense"`
	ChiffreAffaires string   `json:"chiffreAffaire"`
	Salaries        *float64 `json:"nombreSalaries"`
	NombreActivites *int     `json:"nombreActivite"`
	Activites       []struct {
		Publication struct {
			Fiche    string   `json:"identifiantFiche"`
			Objet    string   `json:"objet"`
			Domaines []string `json:"domainesIntervention"`
			Actions  []struct {
				// La clé est mal orthographiée à la source.
				Responsables []string `json:"reponsablesPublics"`
				Decisions    []string `json:"decisionsConcernees"`
				Menees       []string `json:"actionsMenees"`
				Tiers        []string `json:"tiers"`
			} `json:"actionsRepresentationInteret"`
		} `json:"publicationCourante"`
	} `json:"activites"`
}

// repDate lit « 01-01-2026 » ou « 13/02/2025 09:39:12 ».
func repDate(s string) *time.Time {
	if len(s) < 10 {
		return nil
	}
	for _, layout := range []string{"02-01-2006", "02/01/2006"} {
		if d, err := time.Parse(layout, s[:10]); err == nil {
			return &d
		}
	}
	return nil
}

func labels(in []repLabel) []string {
	out := []string{}
	for _, l := range in {
		out = append(out, l.Label)
	}
	return out
}

// union ajoute à out les valeurs de in qu'elle ne porte pas encore.
func union(out, in []string) []string {
	for _, v := range in {
		v = strings.TrimSpace(v)
		found := v == ""
		for _, o := range out {
			found = found || o == v
		}
		if !found {
			out = append(out, v)
		}
	}
	return out
}

type repRows struct {
	org, person, client, exercise, activity [][]any
}

// readRepertoire lit le fichier publication par publication : il pèse plus de
// 130 Mo et n'est jamais chargé en entier.
func readRepertoire(path string, documentID int64) (repRows, error) {
	var out repRows
	f, err := os.Open(path)
	if err != nil {
		return out, err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	for {
		tok, err := dec.Token()
		if err != nil {
			return out, fmt.Errorf("tableau « publications » introuvable : %w", err)
		}
		if s, ok := tok.(string); ok && s == "publications" {
			break
		}
	}
	if _, err := dec.Token(); err != nil { // le « [ » du tableau
		return out, err
	}
	seen := map[string]bool{}
	for dec.More() {
		var p repPublication
		if err := dec.Decode(&p); err != nil {
			return out, err
		}
		key := p.TypeIdentifiant + "|" + p.Identifiant
		if p.Identifiant == "" || p.Denomination == "" || seen[key] {
			continue
		}
		seen[key] = true
		var siren any
		if p.TypeIdentifiant == "SIREN" {
			siren = p.Identifiant
		}
		out.org = append(out.org, []any{p.TypeIdentifiant, p.Identifiant, siren, p.Denomination,
			p.Categorie.Code, p.Categorie.Label, p.Ville, p.Pays, repDate(p.PremierePublication),
			labels(p.Activites.Secteurs), labels(p.Activites.Niveaux), documentID})
		for _, group := range []struct {
			role    string
			persons []repPerson
		}{{"DIRIGEANT", p.Dirigeants}, {"COLLABORATEUR", p.Collaborateurs}} {
			for i, x := range group.persons {
				if strings.TrimSpace(x.Nom) == "" {
					continue
				}
				out.person = append(out.person, []any{p.TypeIdentifiant, p.Identifiant, group.role, i,
					x.Civilite, x.Nom, x.Prenom, x.Fonction})
			}
		}
		for i, c := range p.Clients {
			if c.Denomination == "" {
				continue
			}
			out.client = append(out.client, []any{p.TypeIdentifiant, p.Identifiant, i, c.Denomination, c.Identifiant, c.Ancien})
		}
		exercises := map[int64]bool{}
		for _, e := range p.Exercices {
			x := e.Publication
			if x.ExerciceID == 0 || exercises[x.ExerciceID] {
				continue
			}
			exercises[x.ExerciceID] = true
			out.exercise = append(out.exercise, []any{p.TypeIdentifiant, p.Identifiant, x.ExerciceID,
				repDate(x.Debut), repDate(x.Fin), x.MontantDepense, x.ChiffreAffaires, x.Salaries, x.NombreActivites})
			fiches := map[string]bool{}
			for n, a := range x.Activites {
				pub := a.Publication
				fiche := pub.Fiche
				if fiche == "" {
					fiche = strconv.Itoa(n)
				}
				if fiches[fiche] {
					continue
				}
				fiches[fiche] = true
				who, decisions, actions, thirds := []string{}, []string{}, []string{}, []string{}
				for _, r := range pub.Actions {
					who = union(who, r.Responsables)
					decisions = union(decisions, r.Decisions)
					actions = union(actions, r.Menees)
					thirds = union(thirds, r.Tiers)
				}
				out.activity = append(out.activity, []any{p.TypeIdentifiant, p.Identifiant, x.ExerciceID, fiche,
					pub.Objet, union([]string{}, pub.Domaines), who, decisions, actions, thirds})
			}
		}
	}
	return out, nil
}

// repTable décrit une table à fusionner : ses colonnes, clés d'abord.
type repTable struct {
	name    string
	columns []string
	keys    int
	rows    [][]any
}

// merge remplace le contenu de la table par les lignes lues, sans réécrire
// celles qui n'ont pas changé.
func (t repTable) merge(ctx context.Context, tx pgx.Tx) error {
	tmp := "tmp_" + t.name
	cols := strings.Join(t.columns, ", ")
	if _, err := tx.Exec(ctx, fmt.Sprintf(`CREATE TEMP TABLE %s ON COMMIT DROP AS SELECT %s FROM core.%s WITH NO DATA`,
		tmp, cols, t.name)); err != nil {
		return err
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{tmp}, t.columns, pgx.CopyFromRows(t.rows)); err != nil {
		return err
	}
	var on, set, old, nw, vals []string
	for i, c := range t.columns {
		vals = append(vals, "src."+c)
		if i < t.keys {
			on = append(on, "tgt."+c+" = src."+c)
			continue
		}
		set = append(set, c+" = src."+c)
		old = append(old, "tgt."+c)
		nw = append(nw, "src."+c)
	}
	sql := fmt.Sprintf(`MERGE INTO core.%s AS tgt USING %s AS src ON %s
		WHEN MATCHED AND ROW(%s) IS DISTINCT FROM ROW(%s) THEN UPDATE SET %s
		WHEN NOT MATCHED BY TARGET THEN INSERT (%s) VALUES (%s)
		WHEN NOT MATCHED BY SOURCE THEN DELETE`,
		t.name, tmp, strings.Join(on, " AND "), strings.Join(old, ", "), strings.Join(nw, ", "),
		strings.Join(set, ", "), cols, strings.Join(vals, ", "))
	_, err := tx.Exec(ctx, sql)
	return err
}

// IngestRepertoire charge le répertoire des représentants d'intérêts.
func IngestRepertoire(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive) error {
	srcID, err := arch.EnsureSource(ctx, SourceRepertoire)
	if err != nil {
		return err
	}
	runID, err := arch.StartRun(ctx, srcID, ConnectorVersion)
	if err != nil {
		return err
	}
	fail := func(err error) error {
		arch.EndRun(ctx, runID, "FAILED", nil, err.Error())
		return err
	}
	f, err := arch.Fetch(ctx, srcID, runID, RepertoireURL, ".json")
	if err != nil {
		return fail(err)
	}
	rows, err := readRepertoire(f.Path, f.DocumentID)
	if err != nil {
		return fail(err)
	}
	// Un fichier tronqué effacerait les déclarations absentes.
	if len(rows.org) < 2000 {
		return fail(fmt.Errorf("répertoire incomplet : %d organisations", len(rows.org)))
	}
	org := []string{"type_identifiant", "identifiant"}
	tables := []repTable{
		{"representant_interet", append(org[:2:2], "siren", "denomination", "categorie_code", "categorie", "ville", "pays",
			"premiere_publication", "secteurs", "niveaux", "document_id"), 2, rows.org},
		{"representant_personne", append(org[:2:2], "role", "rang", "civilite", "nom", "prenom", "fonction"), 4, rows.person},
		{"representant_client", append(org[:2:2], "rang", "denomination", "client_identifiant", "ancien"), 3, rows.client},
		{"representant_exercice", append(org[:2:2], "exercice_id", "date_debut", "date_fin", "montant_depense",
			"chiffre_affaires", "nombre_salaries", "nombre_activites"), 3, rows.exercise},
		{"representant_activite", append(org[:2:2], "exercice_id", "fiche", "objet", "domaines", "responsables",
			"decisions", "actions", "tiers"), 4, rows.activity},
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback(ctx)
	for _, t := range tables {
		if err := t.merge(ctx, tx); err != nil {
			return fail(fmt.Errorf("fusion %s : %w", t.name, err))
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fail(err)
	}
	arch.EndRun(ctx, runID, "SUCCESS", map[string]any{
		"organisations": len(rows.org), "personnes": len(rows.person), "clients": len(rows.client),
		"exercices": len(rows.exercise), "activites": len(rows.activity),
	}, "")
	return nil
}
