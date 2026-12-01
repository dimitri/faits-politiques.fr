package communes

import (
	"archive/zip"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"maps"
	"strconv"
	"strings"
	"time"

	"github.com/faits-politiques/faits-politiques/internal/archive"
	"github.com/faits-politiques/faits-politiques/internal/bulkload"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// BANATIC — base nationale sur les intercommunalités, tenue par la Direction
// générale des collectivités locales. C'est la seule source qui dise, commune
// par commune, QUELLES COMPÉTENCES ont été transférées à un groupement.
//
// Sans elle, un budget communal ne se lit pas : deux communes voisines peuvent
// afficher des dépenses de fonctionnement du simple au double parce que l'une a
// transféré la collecte des déchets et l'autre non.
var SourceBANATIC = archive.Source{
	Slug: "banatic", Label: "BANATIC — intercommunalités et compétences",
	Publisher: "Direction générale des collectivités locales", Tier: "PRIMARY_OFFICIAL",
	License:     "Licence Ouverte",
	ReuseClass:  "OPEN",
	Attribution: "Source : BANATIC, Direction générale des collectivités locales",
	Cadence:     "en continu, arrêtés préfectoraux",
	Notes: "L'export national est un tableau dénormalisé : une ligne par couple " +
		"(groupement, membre), une colonne OUI/NON par compétence.",
}

const (
	banaticExportURL     = "https://www.banatic.interieur.gouv.fr/consultation/api/export/pregenere/telecharger/France"
	banaticCompetenceURL = "https://www.banatic.interieur.gouv.fr/consultation/api/referentiel/competence/all"
)

// Colonnes du tableau national, en numérotation 1. Elles sont repérées par
// position et non par titre : le titre sert à vérifier qu'on lit la bonne.
const (
	colDepartment     = 1
	colSiren          = 4
	colName           = 5
	colNature         = 6
	colCreationDate   = 10
	colPopulation     = 40
	colChairTitle     = 42
	colChairName      = 43
	colChairFirstName = 44
	colMemberCount    = 45
	colDelegateCount  = 46
	colMemberSiren    = 47
	colMemberName     = 48
	colCategory       = 49
)

// Les colonnes de compétences, elles, sont bornées par leurs voisines : le
// ministère en ajoute (« Etudes et programmation », publication relevée le
// 1er décembre 2026), et une borne fixe écartait alors la dernière sans rien
// dire.
const (
	headerBeforeCompetencies = "Nombre de compétences exercées"
	headerAfterCompetencies  = "Adhésion siren"
)

// competencyColumns rend les bornes des colonnes de compétences d'après la ligne
// d'en-têtes. Toute colonne comprise entre elles doit figurer dans la
// nomenclature : sinon ses « OUI » seraient perdus en silence.
func competencyColumns(headers map[int]string, index map[string]string) (first, last int, err error) {
	for i, h := range headers {
		switch h {
		case headerBeforeCompetencies:
			first = i + 1
		case headerAfterCompetencies:
			last = i - 1
		}
	}
	if first == 0 || last < first {
		return 0, 0, fmt.Errorf("colonnes de compétences introuvables entre %q et %q",
			headerBeforeCompetencies, headerAfterCompetencies)
	}
	for i := first; i <= last; i++ {
		if _, ok := index[headers[i]]; !ok {
			return 0, 0, fmt.Errorf("colonne %d %q absente de la nomenclature des compétences", i, headers[i])
		}
	}
	return first, last, nil
}

type competency struct {
	Code     string `json:"code"`
	Label    string `json:"libelle"`
	Order    int    `json:"ordre"`
	Category struct {
		Code  string `json:"code"`
		Label string `json:"libelle"`
	} `json:"categorie"`
}

func IngestBANATIC(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive) error {
	srcID, err := arch.EnsureSource(ctx, SourceBANATIC)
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

	// 1. La nomenclature des compétences.
	fComp, err := arch.Fetch(ctx, srcID, runID, banaticCompetenceURL, ".json")
	if err != nil {
		return fail(err)
	}
	nomenclature, competencyIndex, err := loadCompetencies(fComp.Path)
	if err != nil {
		return fail(err)
	}

	// 2. Le tableau national. 76 Mo compressés, 1,4 Go de XML une fois ouvert :
	//    il est lu en flux, jamais chargé en mémoire.
	fExp, err := arch.Fetch(ctx, srcID, runID, banaticExportURL, ".xlsx")
	if err != nil {
		return fail(err)
	}

	// 3. La correspondance SIREN -> code INSEE. BANATIC désigne ses membres par
	//    leur SIREN ; tout le reste de la base par leur code INSEE. L'OFGL
	//    publie les deux sur la même ligne : c'est un appariement d'identifiants,
	//    pas de noms.
	sirenToInsee, err := sirenToInseeMapping(ctx, arch, srcID, runID)
	if err != nil {
		return fail(err)
	}

	connues, err := knownCommunes(ctx, pool)
	if err != nil {
		return fail(err)
	}

	type epci struct {
		name, nature, dep, creation           string
		chairTitle, chairName, chairFirstName string
		population, memberCount               int
		delegateCount                         int
		competencies                          []string
	}
	epcis := map[string]*epci{}
	type member struct{ siren, commune, category string }
	var members []member
	withoutInsee := map[string]bool{}
	unknownSirenCommunes := map[string]bool{}
	communesOutsideCOG := map[string]bool{}
	var memberRows, rejectedCommune, rejectedNonCommune int

	var headers map[int]string
	var firstCompetency, lastCompetency int
	err = iterateXLSX(fExp.Path, func(n int, row map[int]string) error {
		if n == 0 {
			headers = maps.Clone(row)
			// Le tableau est lu par position : si les colonnes bougeaient sans
			// qu'on s'en aperçoive, on chargerait des compétences fausses sous
			// des codes justes. Ce contrôle rend la dérive impossible.
			if headers[colSiren] != "N° SIREN" || headers[colMemberSiren] != "Siren membre" {
				return fmt.Errorf("colonnes inattendues : %q en %d, %q en %d",
					headers[colSiren], colSiren, headers[colMemberSiren], colMemberSiren)
			}
			var err error
			firstCompetency, lastCompetency, err = competencyColumns(headers, competencyIndex)
			return err
		}
		siren := strings.TrimSpace(row[colSiren])
		if siren == "" {
			return nil
		}
		e, ok := epcis[siren]
		if !ok {
			e = &epci{
				name:     strings.TrimSpace(row[colName]),
				nature:   strings.TrimSpace(row[colNature]),
				dep:      departmentCode(row[colDepartment]),
				creation: strings.TrimSpace(row[colCreationDate]),
			}
			e.population = looseAtoi(row[colPopulation])
			e.memberCount = looseAtoi(row[colMemberCount])
			e.delegateCount = looseAtoi(row[colDelegateCount])
			// Le président du groupement. C'est la réponse à « qui décide, si
			// ce n'est le maire » : il arbitre des budgets souvent supérieurs à
			// ceux de ses communes membres, et n'est élu par personne
			// directement — seulement par les conseillers communautaires.
			e.chairTitle = strings.TrimSpace(row[colChairTitle])
			e.chairName = strings.TrimSpace(row[colChairName])
			e.chairFirstName = strings.TrimSpace(row[colChairFirstName])
			for c := firstCompetency; c <= lastCompetency; c++ {
				if strings.EqualFold(strings.TrimSpace(row[c]), "OUI") {
					e.competencies = append(e.competencies, competencyIndex[headers[c]])
				}
			}
			epcis[siren] = e
		}
		memberSiren := strings.TrimSpace(row[colMemberSiren])
		if memberSiren == "" {
			return nil
		}
		memberRows++
		insee, ok := sirenToInsee[memberSiren]
		if !ok || !connues[insee] {
			// Deux situations que l'ancien code confondait. Un membre qui
			// n'est pas une commune — autre groupement, département — est
			// légitimement écarté. Une COMMUNE dont le SIREN est introuvable
			// est une perte : c'est ce qui vidait 97 communes de leur
			// intercommunalité sans lever la moindre erreur. BANATIC dit
			// lui-même quelle nature a le membre.
			if strings.EqualFold(strings.TrimSpace(row[colCategory]), "commune") {
				if !ok {
					unknownSirenCommunes[memberSiren] = true
				} else {
					communesOutsideCOG[memberSiren] = true
				}
				rejectedCommune++
			} else {
				withoutInsee[memberSiren] = true
				rejectedNonCommune++
			}
			return nil
		}
		members = append(members, member{siren, insee, strings.TrimSpace(row[colCategory])})
		return nil
	})
	if err != nil {
		return fail(err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback(ctx)

	for _, c := range nomenclature {
		if _, err := tx.Exec(ctx, `
			INSERT INTO ref.competence (code, libelle, categorie_code, categorie, ordre)
			VALUES ($1,$2,$3,$4,$5)
			ON CONFLICT (code) DO UPDATE SET libelle = EXCLUDED.libelle,
			  categorie_code = EXCLUDED.categorie_code, categorie = EXCLUDED.categorie`,
			c.Code, c.Label, c.Category.Code, c.Category.Label, c.Order); err != nil {
			return fail(err)
		}
	}

	// MERGE plutôt que DELETE+COPY, sur les trois tables : ce connecteur en est
	// l'unique propriétaire, et l'ancien DELETE payait le prix des triggers RI
	// (dont la cascade epci -> epci_membre/epci_competence) pour l'intégralité
	// des 9 000 groupements et de leurs adhésions/compétences à chaque
	// republication, changement ou non. epci d'abord (parent), puis ses deux
	// tables filles — un groupement dissous disparaît par la fusion de core.
	// epci elle-même (WHEN NOT MATCHED BY SOURCE, cascade FK) aussi bien que
	// par celle de ses filles.
	var lignesE, lignesC [][]any
	for siren, e := range epcis {
		var creation any
		if t, err := time.Parse("02/01/2006", e.creation); err == nil {
			creation = t
		}
		lignesE = append(lignesE, []any{siren, e.name, e.nature, nullIfEmpty(e.dep), creation,
			nullIfZero(e.population), nullIfZero(e.memberCount), srcID,
			nullIfEmpty(e.chairTitle), nullIfEmpty(e.chairName), nullIfEmpty(e.chairFirstName), nullIfZero(e.delegateCount)})
		for _, c := range e.competencies {
			lignesC = append(lignesC, []any{siren, c})
		}
	}
	if _, err := tx.Exec(ctx, `
		CREATE TEMP TABLE tmp_epci (
			siren text, nom text, nature_juridique text, code_departement text, date_creation date,
			population_totale int, nb_membres int, source_id bigint,
			president_civilite text, president_nom text, president_prenom text, nb_delegues int
		) ON COMMIT DROP`); err != nil {
		return fail(err)
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"tmp_epci"},
		[]string{"siren", "nom", "nature_juridique", "code_departement", "date_creation",
			"population_totale", "nb_membres", "source_id",
			"president_civilite", "president_nom", "president_prenom", "nb_delegues"},
		pgx.CopyFromRows(lignesE)); err != nil {
		return fail(fmt.Errorf("copie des groupements : %w", err))
	}
	if _, err := tx.Exec(ctx, `
		MERGE INTO core.epci AS tgt
		USING tmp_epci AS src
		ON tgt.siren = src.siren
		WHEN MATCHED AND (tgt.nom, tgt.nature_juridique, tgt.code_departement, tgt.date_creation,
		                   tgt.population_totale, tgt.nb_membres, tgt.source_id,
		                   tgt.president_civilite, tgt.president_nom, tgt.president_prenom,
		                   tgt.nb_delegues)
		                  IS DISTINCT FROM
		                  (src.nom, src.nature_juridique, src.code_departement, src.date_creation,
		                   src.population_totale, src.nb_membres, src.source_id,
		                   src.president_civilite, src.president_nom, src.president_prenom,
		                   src.nb_delegues) THEN
		    UPDATE SET nom = src.nom, nature_juridique = src.nature_juridique,
		               code_departement = src.code_departement, date_creation = src.date_creation,
		               population_totale = src.population_totale, nb_membres = src.nb_membres,
		               source_id = src.source_id, president_civilite = src.president_civilite,
		               president_nom = src.president_nom, president_prenom = src.president_prenom,
		               nb_delegues = src.nb_delegues
		WHEN NOT MATCHED BY TARGET THEN
		    INSERT (siren, nom, nature_juridique, code_departement, date_creation,
		            population_totale, nb_membres, source_id,
		            president_civilite, president_nom, president_prenom, nb_delegues)
		    VALUES (src.siren, src.nom, src.nature_juridique, src.code_departement, src.date_creation,
		            src.population_totale, src.nb_membres, src.source_id,
		            src.president_civilite, src.president_nom, src.president_prenom, src.nb_delegues)
		WHEN NOT MATCHED BY SOURCE THEN DELETE`); err != nil {
		return fail(fmt.Errorf("fusion des groupements : %w", err))
	}

	vus := map[string]bool{}
	var lignesM [][]any
	var rejetDoublon int
	for _, m := range members {
		k := m.siren + "|" + m.commune
		if vus[k] {
			rejetDoublon++
			continue
		}
		vus[k] = true
		lignesM = append(lignesM, []any{m.siren, m.commune, COGVintage, m.siren, nullIfEmpty(m.category)})
	}
	if _, err := tx.Exec(ctx, `
		CREATE TEMP TABLE tmp_epci_membre (
			epci_siren text, commune_code text, cog_millesime int, membre_siren text, categorie text
		) ON COMMIT DROP`); err != nil {
		return fail(err)
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"tmp_epci_membre"},
		[]string{"epci_siren", "commune_code", "cog_millesime", "membre_siren", "categorie"},
		pgx.CopyFromRows(lignesM)); err != nil {
		return fail(fmt.Errorf("copie des membres : %w", err))
	}
	err = bulkload.WithoutFKConstraints(ctx, tx, "core.epci_membre", func() error {
		_, err := tx.Exec(ctx, `
			MERGE INTO core.epci_membre AS tgt
			USING tmp_epci_membre AS src
			ON tgt.epci_siren = src.epci_siren AND tgt.commune_code = src.commune_code
			WHEN MATCHED AND (tgt.cog_millesime, tgt.membre_siren, tgt.categorie)
			                  IS DISTINCT FROM (src.cog_millesime, src.membre_siren, src.categorie) THEN
			    UPDATE SET cog_millesime = src.cog_millesime, membre_siren = src.membre_siren,
			               categorie = src.categorie
			WHEN NOT MATCHED BY TARGET THEN
			    INSERT (epci_siren, commune_code, cog_millesime, membre_siren, categorie)
			    VALUES (src.epci_siren, src.commune_code, src.cog_millesime, src.membre_siren, src.categorie)
			WHEN NOT MATCHED BY SOURCE THEN DELETE`)
		return err
	})
	if err != nil {
		return fail(fmt.Errorf("fusion des membres : %w", err))
	}

	if _, err := tx.Exec(ctx, `
		CREATE TEMP TABLE tmp_epci_competence (epci_siren text, competence_code text) ON COMMIT DROP`); err != nil {
		return fail(err)
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"tmp_epci_competence"},
		[]string{"epci_siren", "competence_code"}, pgx.CopyFromRows(lignesC)); err != nil {
		return fail(fmt.Errorf("copie des compétences : %w", err))
	}
	err = bulkload.WithoutFKConstraints(ctx, tx, "core.epci_competence", func() error {
		_, err := tx.Exec(ctx, `
			MERGE INTO core.epci_competence AS tgt
			USING tmp_epci_competence AS src
			ON tgt.epci_siren = src.epci_siren AND tgt.competence_code = src.competence_code
			WHEN NOT MATCHED BY TARGET THEN
			    INSERT (epci_siren, competence_code) VALUES (src.epci_siren, src.competence_code)
			WHEN NOT MATCHED BY SOURCE THEN DELETE`)
		return err
	})
	if err != nil {
		return fail(fmt.Errorf("fusion des compétences : %w", err))
	}

	if err := tx.Commit(ctx); err != nil {
		return fail(err)
	}
	// Convention de complétude lue par cmd/verify : toute ligne d'adhésion lue
	// est chargée ou rejetée sous un motif nommé.
	arch.EndRun(ctx, runID, "SUCCESS", map[string]any{
		"lignes_recues":             memberRows,
		"lignes_chargees":           len(lignesM),
		"rejet_membre_non_commune":  rejectedNonCommune,
		"rejet_commune_non_resolue": rejectedCommune,
		"rejet_doublon":             rejetDoublon,
		"groupements":               len(lignesE),
		"competences_exercees":      len(lignesC),
		"communes_siren_inconnu":    len(unknownSirenCommunes),
		"communes_hors_cog":         len(communesOutsideCOG),
	}, "")
	fmt.Printf("  BANATIC : %d groupements, %d adhésions de communes, %d compétences exercées\n",
		len(lignesE), len(lignesM), len(lignesC))
	fmt.Printf("  %d membres qui ne sont pas des communes (autres groupements, départements) : ignorés\n",
		len(withoutInsee))
	if n := len(unknownSirenCommunes) + len(communesOutsideCOG); n > 0 {
		fmt.Printf("  ATTENTION : %d communes membres non résolues (%d SIREN inconnus, %d hors COG %d)\n",
			n, len(unknownSirenCommunes), len(communesOutsideCOG), COGVintage)
	}
	return nil
}

// banaticSirenMappingURL : seule source de vérité pour
// sirenToInseeMapping et pour DownloadTargets, pour que les deux ne puissent
// pas diverger.
func banaticSirenMappingURL() string {
	return "https://data.ofgl.fr/api/explore/v2.1/catalog/datasets/" + ofglDataset +
		"/exports/csv?delimiter=%3B&select=com_code,siren,exer&where=" +
		"agregat%3D%22Encours%20de%20dette%22"
}

// sirenToInseeMapping construit SIREN -> code INSEE à partir de l'OFGL, qui
// publie les deux identifiants sur la même ligne.
func sirenToInseeMapping(ctx context.Context, arch *archive.Archive, srcID, runID int64) (map[string]string, error) {
	// Tous les exercices, pas le seul dernier. La correspondance lisait
	// autrefois l'exercice 2025 seul : or les comptes d'une année ne sont
	// complets que tard l'année suivante, et en septembre 2026 environ deux
	// cents communes n'avaient pas encore de compte 2025 publié. Elles
	// n'avaient donc pas de SIREN, et disparaissaient en silence de leur
	// intercommunalité — 97 des 101 communes « sans EPCI » venaient de là.
	// L'agrégat ne sert qu'à obtenir une ligne par commune et par exercice.
	f, err := arch.Fetch(ctx, srcID, runID, banaticSirenMappingURL(), ".csv")
	if err != nil {
		return nil, err
	}
	recs, err := readCSV(f.Path, ';')
	if err != nil {
		return nil, err
	}
	// Un SIREN peut, rarement, avoir désigné deux codes INSEE au fil des
	// fusions : on retient l'exercice le plus récent. Les dates ISO se comparent
	// comme des chaînes.
	out := make(map[string]string, len(recs))
	annee := make(map[string]string, len(recs))
	for _, r := range recs {
		s, c, e := r["siren"], r["com_code"], r["exer"]
		if s == "" || c == "" {
			continue
		}
		if prev, ok := annee[s]; !ok || e > prev {
			out[s], annee[s] = c, e
		}
	}
	return out, nil
}

// loadCompetencies renvoie la nomenclature et l'index libellé -> code. Le
// tableau national ne nomme ses colonnes que par le libellé ; c'est le même
// producteur qui publie les deux, l'égalité est donc exacte et vérifiée (125
// libellés sur 125 s'apparient).
func loadCompetencies(path string) ([]competency, map[string]string, error) {
	b, err := readFile(path)
	if err != nil {
		return nil, nil, err
	}
	var doc struct {
		Data []competency `json:"data"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, nil, err
	}
	if len(doc.Data) == 0 {
		return nil, nil, fmt.Errorf("%s : aucune compétence", path)
	}
	index := make(map[string]string, len(doc.Data))
	for _, c := range doc.Data {
		index[c.Label] = c.Code
	}
	return doc.Data, index, nil
}

// iterateXLSX lit la première feuille d'un classeur en flux et appelle fn une
// fois par ligne, avec les cellules indexées en numérotation 1.
//
// Écrit à la main plutôt que par une bibliothèque : le fichier fait 1,4 Go une
// fois décompressé, et les lecteurs XLSX courants construisent le classeur
// entier en mémoire. Un flux de jetons n'en garde qu'une ligne. Le classeur
// n'utilise pas de table de chaînes partagées — toutes les valeurs sont en
// ligne — ce qui rend la lecture d'autant plus directe.
func iterateXLSX(path string, fn func(n int, row map[int]string) error) error {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer zr.Close()

	var sheet *zip.File
	for _, f := range zr.File {
		if f.Name == "xl/worksheets/sheet1.xml" {
			sheet = f
			break
		}
	}
	if sheet == nil {
		return fmt.Errorf("%s : feuille introuvable", path)
	}
	rc, err := sheet.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	dec := xml.NewDecoder(rc)
	var (
		n       int
		row     map[int]string
		col     int
		dansCel bool
		valeur  strings.Builder
	)
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "row":
				row = map[int]string{}
			case "c":
				col = 0
				for _, a := range t.Attr {
					if a.Name.Local == "r" {
						col = columnFromRef(a.Value)
					}
				}
				dansCel = true
				valeur.Reset()
			case "t", "v":
				// le texte est collecté par le cas CharData ci-dessous
			}
		case xml.CharData:
			if dansCel {
				valeur.Write(t)
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "c":
				if row != nil && col > 0 {
					row[col] = valeur.String()
				}
				dansCel = false
			case "row":
				if err := fn(n, row); err != nil {
					return err
				}
				n++
				row = nil
			}
		}
	}
}

// columnFromRef traduit « BC1234 » en 55.
func columnFromRef(ref string) int {
	n := 0
	for _, c := range ref {
		if c < 'A' || c > 'Z' {
			break
		}
		n = n*26 + int(c-'A') + 1
	}
	return n
}

func departmentCode(s string) string {
	// « 01 - Ain » -> « 01 »
	if i := strings.Index(s, " - "); i > 0 {
		return strings.TrimSpace(s[:i])
	}
	return strings.TrimSpace(s)
}

func looseAtoi(s string) int {
	s = strings.TrimSpace(strings.ReplaceAll(s, " ", ""))
	s = strings.ReplaceAll(s, " ", "")
	if i := strings.IndexAny(s, ",."); i >= 0 {
		s = s[:i]
	}
	n, _ := strconv.Atoi(s)
	return n
}

func nullIfZero(n int) any {
	if n == 0 {
		return nil
	}
	return n
}
