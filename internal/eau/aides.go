package eau

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/faits-politiques/faits-politiques/internal/archive"
	"github.com/faits-politiques/faits-politiques/internal/bulkload"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xuri/excelize/v2"
)

const ConnectorVersionAides = "eau-aides-v1"

// SourceAidesLoireBretagne : décisions d'aide, un fichier par programme
// d'intervention. Seuls les 11e (2019-2024) et 12e (2025-2030, en cours)
// sont chargés — le 10e programme (2013-2018) a un format de colonnes
// différent à chaque millésime, vérifié à l'inspection, pas encore repris.
// Les URL sont datées (« liste arrêtée au ... ») : l'agence republie un
// nouveau fichier à chaque mise à jour plutôt que de faire vivre une URL
// stable — à réviser périodiquement depuis la page qui les liste.
var SourceAidesLoireBretagne = archive.Source{
	Slug: "aides-agence-eau-loire-bretagne", Label: "Agence de l'eau Loire-Bretagne — décisions d'aide (11e et 12e programmes)",
	Publisher: "Agence de l'eau Loire-Bretagne", Tier: "PRIMARY_OFFICIAL",
	License: "Licence Ouverte v2.0", ReuseClass: "OPEN",
	Attribution: "Source : Agence de l'eau Loire-Bretagne",
	Cadence:     "mise à jour irrégulière (liste cumulative arrêtée à une date)",
	Notes: "10e programme (2013-2018) non chargé : chaque année a son propre jeu de colonnes " +
		"(2013-2015 partagent un format, 2016 et 2018 en ont chacun un autre, vérifié à " +
		"l'inspection avant de renoncer plutôt que de deviner un format commun).",
}

// SourceAidesArtoisPicardie : conventions de subvention publiées au format
// standard fixé par le décret n° 2017-779 du 5 mai 2017 (données
// essentielles des conventions de subvention supérieures à 23 000 €).
var SourceAidesArtoisPicardie = archive.Source{
	Slug: "aides-agence-eau-artois-picardie", Label: "Agence de l'eau Artois-Picardie — conventions de subvention",
	Publisher: "Agence de l'eau Artois-Picardie", Tier: "PRIMARY_OFFICIAL",
	License: "Licence Ouverte v2.0", ReuseClass: "OPEN",
	Attribution: "Source : Agence de l'eau Artois-Picardie",
	Cadence:     "continue (publication réglementaire, décret n° 2017-779)",
}

// SourceAidesRhinMeuse : bilan consolidé publié directement par l'agence
// (pas de fichier par programme comme Loire-Bretagne, pas de format
// réglementaire décret n° 2017-779 comme Artois-Picardie) — une seule
// feuille, 2000-2026, vérifiée sans ligne à colonnes vides ou montant
// manquant à l'inspection.
var SourceAidesRhinMeuse = archive.Source{
	Slug: "aides-agence-eau-rhin-meuse", Label: "Agence de l'eau Rhin-Meuse — bilan des aides accordées",
	Publisher: "Agence de l'eau Rhin-Meuse", Tier: "PRIMARY_OFFICIAL",
	License: "Licence Ouverte v2.0", ReuseClass: "OPEN",
	Attribution: "Source : Agence de l'eau Rhin-Meuse",
	Cadence:     "mise à jour irrégulière (bilan cumulatif republié à une date)",
	Notes: "Ni date de décision ni SIRET du bénéficiaire ne sont publiés dans ce fichier " +
		"(à la différence de Loire-Bretagne et Artois-Picardie) : laissés NULL, jamais " +
		"reconstruits. En contrepartie, ce fichier publie un type de bénéficiaire " +
		"(collectivité, entreprise, particulier...) qu'aucune des deux autres sources " +
		"chargées ne fournit — chargé dans la nouvelle colonne type_beneficiaire. 40 " +
		"dossiers (sur 40 245) sont soldés à 0 € : un projet approuvé puis non financé " +
		"au règlement final, vérifié à l'inspection (tous au stade « Soldé »), pas une " +
		"anomalie de lecture — laissés tels quels plutôt qu'exclus.",
}

const (
	urlAidesLB11P = "https://aides-redevances.eau-loire-bretagne.fr/files/live/sites/aides-redevances/files/Aides-11/Decisions-daides/TAB_decisions_aides_AELB_11P_20241212.xlsx"
	urlAidesLB12P = "https://aides-redevances.eau-loire-bretagne.fr/files/live/sites/aides-redevances/files/Aides-12prog/Decisions-daides/TAB_decisions_aides_AELB_12P_cumul_20260626.xlsx"

	urlAidesAP1011 = "https://static.data.gouv.fr/resources/conventions-de-subvention-signees/20260513-062710/aidesattribueesaeap-10-11-prg.csv"
	urlAidesAP12   = "https://static.data.gouv.fr/resources/conventions-de-subvention-signees/20261108-073123/aidesattribueesaeap-12-prg-08112026.csv"

	urlAidesRM = "https://www.eau-rhin-meuse.fr/upload/Bilan_Aides_AERM.xlsx"
)

type aideRow struct {
	Programme         string
	Year              int
	DecisionDate      *string
	DecisionReference *string
	BeneficiaryName   string
	BeneficiarySiret  *string
	DepartmentCode    *string
	CodeInseeCommune  *string
	Purpose           *string
	AmountEUR         float64
	Nature            *string
	BeneficiaryType   *string
}

func normalizeHeader(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func parseAidAmount(s string) (float64, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", ""))
	if s == "" {
		return 0, fmt.Errorf("montant vide")
	}
	return strconv.ParseFloat(s, 64)
}

// parseAmountEUR lit un montant suivi du symbole € (format Rhin-Meuse,
// « 74,700.00 € » — séparateur de milliers virgule, décimales point, comme
// parseAidAmount, mais avec le symbole monétaire en plus à retirer).
func parseAmountEUR(s string) (float64, error) {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "€"))
	return parseAidAmount(s)
}

// loadLBSheet lit un fichier de décisions d'aide Loire-Bretagne dont la
// ligne 0 est un titre fusionné et la ligne 1 porte les en-têtes réels — un
// format vérifié identique entre le 11e et le 12e programme, malgré des
// colonnes différentes d'un programme à l'autre.
func loadLBSheet(path, programme string, colYear, colDept, colSiret, colBeneficiary, colPurpose, colAmount, colNature, colDecision, colDate string) ([]aideRow, error) {
	wb, err := excelize.OpenFile(path)
	if err != nil {
		return nil, fmt.Errorf("classeur illisible : %w", err)
	}
	defer wb.Close()
	sheets := wb.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("classeur sans feuille")
	}
	rows, err := wb.GetRows(sheets[0])
	if err != nil {
		return nil, err
	}
	if len(rows) < 3 {
		return nil, fmt.Errorf("moins de 3 lignes (titre + en-tête + données attendues)")
	}
	header := rows[1]
	idx := map[string]int{}
	for i, h := range header {
		idx[normalizeHeader(h)] = i
	}
	required := []string{colYear, colBeneficiary, colPurpose, colAmount, colNature, colDecision, colDate}
	for _, c := range required {
		if _, ok := idx[c]; !ok {
			return nil, fmt.Errorf("colonne %q absente — le format a peut-être changé", c)
		}
	}
	get := func(r []string, col string) string {
		i, ok := idx[col]
		if !ok || i >= len(r) {
			return ""
		}
		return strings.TrimSpace(r[i])
	}
	orNil := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}

	var entries []aideRow
	for n, r := range rows[2:] {
		yearStr := get(r, colYear)
		year, err := strconv.Atoi(yearStr)
		if err != nil {
			return nil, fmt.Errorf("ligne %d, année illisible %q : %w", n+3, yearStr, err)
		}
		amount, err := parseAidAmount(get(r, colAmount))
		if err != nil {
			return nil, fmt.Errorf("ligne %d, montant illisible : %w", n+3, err)
		}
		beneficiary := get(r, colBeneficiary)
		if beneficiary == "" {
			return nil, fmt.Errorf("ligne %d : bénéficiaire vide", n+3)
		}
		var dept, siret *string
		if colDept != "" {
			dept = orNil(get(r, colDept))
		}
		if colSiret != "" {
			siret = orNil(get(r, colSiret))
		}
		entries = append(entries, aideRow{
			Programme:         programme,
			Year:              year,
			DecisionDate:      orNil(get(r, colDate)),
			DecisionReference: orNil(get(r, colDecision)),
			BeneficiaryName:   beneficiary,
			BeneficiarySiret:  siret,
			DepartmentCode:    dept,
			Purpose:           orNil(get(r, colPurpose)),
			AmountEUR:         amount,
			Nature:            orNil(get(r, colNature)),
		})
	}
	return entries, nil
}

// loadArtoisPicardieCSV lit un fichier « données essentielles des
// conventions de subvention » (décret n° 2017-779) : colonnes fixées par
// arrêté, séparateur point-virgule, jamais de code département ou commune
// (seul le SIRET du bénéficiaire situe l'entité).
func loadArtoisPicardieCSV(path, programme string) ([]aideRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	cr := csv.NewReader(f)
	cr.Comma = ';'
	cr.LazyQuotes = true
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("en-tête illisible : %w", err)
	}
	idx := map[string]int{}
	for i, c := range header {
		idx[strings.TrimPrefix(strings.TrimSpace(c), string(rune(0xFEFF)))] = i
	}
	required := []string{"dateConvention", "referenceDecision", "nomBeneficiaire", "idBeneficiaire", "objet", "montant", "nature"}
	for _, c := range required {
		if _, ok := idx[c]; !ok {
			return nil, fmt.Errorf("colonne %q absente — le format a peut-être changé", c)
		}
	}
	get := func(r []string, col string) string {
		i := idx[col]
		if i >= len(r) {
			return ""
		}
		return strings.TrimSpace(r[i])
	}
	orNil := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}

	var entries []aideRow
	n := 1
	for {
		r, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("ligne %d illisible : %w", n+1, err)
		}
		n++
		// La publication du 8 novembre 2026 se termine par des milliers de
		// lignes entièrement vides, qui ne décrivent aucune convention.
		if strings.TrimSpace(strings.Join(r, "")) == "" {
			continue
		}
		date := get(r, "dateConvention")
		if len(date) < 4 {
			return nil, fmt.Errorf("ligne %d : date de convention illisible %q", n, date)
		}
		year, err := strconv.Atoi(date[:4])
		if err != nil {
			return nil, fmt.Errorf("ligne %d, année illisible depuis %q : %w", n, date, err)
		}
		amount, err := parseAidAmount(get(r, "montant"))
		if err != nil {
			return nil, fmt.Errorf("ligne %d, montant illisible : %w", n, err)
		}
		beneficiary := get(r, "nomBeneficiaire")
		if beneficiary == "" {
			return nil, fmt.Errorf("ligne %d : bénéficiaire vide", n)
		}
		entries = append(entries, aideRow{
			Programme:         programme,
			Year:              year,
			DecisionDate:      orNil(date),
			DecisionReference: orNil(get(r, "referenceDecision")),
			BeneficiaryName:   beneficiary,
			BeneficiarySiret:  orNil(get(r, "idBeneficiaire")),
			Purpose:           orNil(get(r, "objet")),
			AmountEUR:         amount,
			Nature:            orNil(get(r, "nature")),
		})
	}
	if entries == nil {
		return nil, fmt.Errorf("aucune ligne lue")
	}
	return entries, nil
}

// inseeCodeFromLocation extrait le code commune d'un champ « NNNNN -
// NOM DE COMMUNE » (format Rhin-Meuse) — seulement si les 5 premiers
// caractères sont bien numériques, jamais une supposition sur le reste du
// format.
func inseeCodeFromLocation(s string) *string {
	before, _, found := strings.Cut(s, " - ")
	if !found {
		return nil
	}
	before = strings.TrimSpace(before)
	if len(before) != 5 {
		return nil
	}
	for _, r := range before {
		if r < '0' || r > '9' {
			if before[:2] != "2A" && before[:2] != "2B" { // Corse
				return nil
			}
			break
		}
	}
	return &before
}

// loadAidesRhinMeuse lit le bilan consolidé de l'agence — une feuille
// unique, ligne 0 titre, ligne 1 en-têtes, colonnes vérifiées à
// l'inspection (voir SourceAidesRhinMeuse.Notes pour ce qui manque par
// rapport aux deux autres sources).
func loadAidesRhinMeuse(path string) ([]aideRow, error) {
	wb, err := excelize.OpenFile(path)
	if err != nil {
		return nil, fmt.Errorf("classeur illisible : %w", err)
	}
	defer wb.Close()
	sheets := wb.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("classeur sans feuille")
	}
	rows, err := wb.GetRows(sheets[0])
	if err != nil {
		return nil, err
	}
	if len(rows) < 3 {
		return nil, fmt.Errorf("moins de 3 lignes (titre + en-tête + données attendues)")
	}
	header := rows[1]
	idx := map[string]int{}
	for i, h := range header {
		idx[normalizeHeader(h)] = i
	}
	required := []string{"Référence du projet", "Référence au programme", "Année d'attribution de l'aide",
		"Département de l'opération", "Nom du maître d'ouvrage", "Type de maitre d'ouvrage",
		"Localisation du maître d'ouvrage", "Description du projet", "Montant de l'aide accordée"}
	for _, c := range required {
		if _, ok := idx[c]; !ok {
			return nil, fmt.Errorf("colonne %q absente — le format a peut-être changé", c)
		}
	}
	get := func(r []string, col string) string {
		i, ok := idx[col]
		if !ok || i >= len(r) {
			return ""
		}
		return strings.TrimSpace(r[i])
	}
	orNil := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}

	var entries []aideRow
	for n, r := range rows[2:] {
		yearStr := get(r, "Année d'attribution de l'aide")
		year, err := strconv.Atoi(yearStr)
		if err != nil {
			return nil, fmt.Errorf("ligne %d, année illisible %q : %w", n+3, yearStr, err)
		}
		amount, err := parseAmountEUR(get(r, "Montant de l'aide accordée"))
		if err != nil {
			return nil, fmt.Errorf("ligne %d, montant illisible : %w", n+3, err)
		}
		beneficiary := get(r, "Nom du maître d'ouvrage")
		if beneficiary == "" {
			return nil, fmt.Errorf("ligne %d : bénéficiaire vide", n+3)
		}
		entries = append(entries, aideRow{
			Programme:         get(r, "Référence au programme"),
			Year:              year,
			DecisionReference: orNil(get(r, "Référence du projet")),
			BeneficiaryName:   beneficiary,
			DepartmentCode:    orNil(get(r, "Département de l'opération")),
			CodeInseeCommune:  inseeCodeFromLocation(get(r, "Localisation du maître d'ouvrage")),
			Purpose:           orNil(get(r, "Description du projet")),
			AmountEUR:         amount,
			BeneficiaryType:   orNil(get(r, "Type de maitre d'ouvrage")),
		})
	}
	if entries == nil {
		return nil, fmt.Errorf("aucune ligne lue")
	}
	return entries, nil
}

// quoteLiteral échappe un littéral SQL. N'est appelé que sur agency, une
// constante Go du connecteur (jamais une donnée venue du fichier source) —
// mais la vue temporaire scopée ci-dessous ne peut pas se paramétrer
// autrement qu'en construisant son texte.
func quoteLiteral(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// loadAndInsert fusionne les décisions d'une agence. MERGE plutôt que
// DELETE(scopé par agence+programme)+COPY : l'ancien DELETE payait le prix
// des triggers RI pour l'intégralité des programmes d'une agence à chaque
// republication, changement ou non. Pas de clé naturelle publiée par les
// sources — chaque fichier contient de vrais doublons sur toutes les
// colonnes publiées (vérifié via GROUP BY, ex. ARTOIS_PICARDIE/10e-11e/
// 20-I-035/2020) — donc rang fixe la position d'apparition dans le fichier
// pour chaque (agence, programme) (migration 0183), la même logique que
// core.declaration_item (HATVP).
func loadAndInsert(ctx context.Context, pool *pgxpool.Pool, agency string, entries []aideRow, srcID int64) error {
	if len(entries) == 0 {
		return fmt.Errorf("%s : aucune ligne à charger", agency)
	}
	rankByProgram := map[string]int{}
	rows := make([][]any, 0, len(entries))
	for _, l := range entries {
		rank := rankByProgram[l.Programme]
		rankByProgram[l.Programme] = rank + 1
		rows = append(rows, []any{
			agency, l.Programme, rank, l.Year, l.DecisionDate, l.DecisionReference,
			l.BeneficiaryName, l.BeneficiarySiret, l.DepartmentCode, l.CodeInseeCommune,
			l.Purpose, l.AmountEUR, l.Nature, l.BeneficiaryType, srcID,
		})
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, fmt.Sprintf(`
		CREATE TEMP TABLE tmp_aide_agence_eau (
			agence text, programme text, rang int, annee int, date_decision text, reference_decision text,
			nom_beneficiaire text, siret_beneficiaire text, code_departement text, code_insee_commune text,
			objet text, montant_eur numeric, nature text, type_beneficiaire text, source_id bigint
		) ON COMMIT DROP;
		CREATE OR REPLACE TEMPORARY VIEW aide_agence_eau_scope AS
		  SELECT * FROM core.aide_agence_eau WHERE agence = %s
		  WITH LOCAL CHECK OPTION`, quoteLiteral(agency))); err != nil {
		return err
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"tmp_aide_agence_eau"},
		[]string{"agence", "programme", "rang", "annee", "date_decision", "reference_decision",
			"nom_beneficiaire", "siret_beneficiaire", "code_departement", "code_insee_commune",
			"objet", "montant_eur", "nature", "type_beneficiaire", "source_id"},
		pgx.CopyFromRows(rows)); err != nil {
		return fmt.Errorf("%s : %w", agency, err)
	}
	err = bulkload.WithoutFKConstraints(ctx, tx, "core.aide_agence_eau", func() error {
		_, err := tx.Exec(ctx, `
			MERGE INTO aide_agence_eau_scope AS tgt
			USING tmp_aide_agence_eau AS src
			ON tgt.programme = src.programme AND tgt.rang = src.rang
			WHEN MATCHED AND (tgt.annee, tgt.date_decision, tgt.reference_decision, tgt.nom_beneficiaire,
			                   tgt.siret_beneficiaire, tgt.code_departement, tgt.code_insee_commune,
			                   tgt.objet, tgt.montant_eur, tgt.nature, tgt.type_beneficiaire, tgt.source_id)
			                  IS DISTINCT FROM
			                  (src.annee, src.date_decision, src.reference_decision, src.nom_beneficiaire,
			                   src.siret_beneficiaire, src.code_departement, src.code_insee_commune,
			                   src.objet, src.montant_eur, src.nature, src.type_beneficiaire, src.source_id) THEN
			    UPDATE SET annee = src.annee, date_decision = src.date_decision,
			               reference_decision = src.reference_decision, nom_beneficiaire = src.nom_beneficiaire,
			               siret_beneficiaire = src.siret_beneficiaire, code_departement = src.code_departement,
			               code_insee_commune = src.code_insee_commune, objet = src.objet,
			               montant_eur = src.montant_eur, nature = src.nature,
			               type_beneficiaire = src.type_beneficiaire, source_id = src.source_id
			WHEN NOT MATCHED BY TARGET THEN
			    INSERT (agence, programme, rang, annee, date_decision, reference_decision, nom_beneficiaire,
			            siret_beneficiaire, code_departement, code_insee_commune, objet, montant_eur, nature,
			            type_beneficiaire, source_id)
			    VALUES (src.agence, src.programme, src.rang, src.annee, src.date_decision, src.reference_decision,
			            src.nom_beneficiaire, src.siret_beneficiaire, src.code_departement, src.code_insee_commune,
			            src.objet, src.montant_eur, src.nature, src.type_beneficiaire, src.source_id)
			WHEN NOT MATCHED BY SOURCE THEN DELETE`)
		return err
	})
	if err != nil {
		return fmt.Errorf("%s : fusion : %w", agency, err)
	}
	return tx.Commit(ctx)
}

// IngestAidesLoireBretagne charge les décisions d'aide des 11e et 12e
// programmes de l'agence de l'eau Loire-Bretagne.
func IngestAidesLoireBretagne(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive) error {
	srcID, err := arch.EnsureSource(ctx, SourceAidesLoireBretagne)
	if err != nil {
		return err
	}
	runID, err := arch.StartRun(ctx, srcID, ConnectorVersionAides)
	if err != nil {
		return err
	}
	fail := func(err error) error {
		arch.EndRun(ctx, runID, "FAILED", nil, err.Error())
		return err
	}

	f11, err := arch.Fetch(ctx, srcID, runID, urlAidesLB11P, ".xlsx")
	if err != nil {
		return fail(err)
	}
	entries11, err := loadLBSheet(f11.Path, "11e",
		"Année d'engagement", "Dépt", "N° SIRET du bénéficiaire", "Raison sociale bénéficiaire",
		"Descriptif du dossier", "Aide en €", "Type de financement", "N° de décision", "Date de décision")
	if err != nil {
		return fail(fmt.Errorf("11e programme : %w", err))
	}

	f12, err := arch.Fetch(ctx, srcID, runID, urlAidesLB12P, ".xlsx")
	if err != nil {
		return fail(err)
	}
	entries12, err := loadLBSheet(f12.Path, "12e",
		"Année", "Dépt", "SIRET", "Maître d'ouvrage",
		"Libellé Aide", "Montant aide (€)", "Nature aide", "N° décision", "Date de la décision")
	if err != nil {
		return fail(fmt.Errorf("12e programme : %w", err))
	}

	if err := loadAndInsert(ctx, pool, "LOIRE_BRETAGNE", append(entries11, entries12...), srcID); err != nil {
		return fail(err)
	}
	arch.EndRun(ctx, runID, "SUCCESS", map[string]any{"aides_11e": len(entries11), "aides_12e": len(entries12)}, "")
	fmt.Printf("  Aides Loire-Bretagne : %d (11e programme) + %d (12e programme)\n", len(entries11), len(entries12))
	return nil
}

// IngestAidesArtoisPicardie charge les conventions de subvention publiées
// par l'agence de l'eau Artois-Picardie au format décret n° 2017-779.
func IngestAidesArtoisPicardie(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive) error {
	srcID, err := arch.EnsureSource(ctx, SourceAidesArtoisPicardie)
	if err != nil {
		return err
	}
	runID, err := arch.StartRun(ctx, srcID, ConnectorVersionAides)
	if err != nil {
		return err
	}
	fail := func(err error) error {
		arch.EndRun(ctx, runID, "FAILED", nil, err.Error())
		return err
	}

	f1011, err := arch.Fetch(ctx, srcID, runID, urlAidesAP1011, ".csv")
	if err != nil {
		return fail(err)
	}
	entries1011, err := loadArtoisPicardieCSV(f1011.Path, "10e-11e")
	if err != nil {
		return fail(fmt.Errorf("10e-11e programme : %w", err))
	}

	f12, err := arch.Fetch(ctx, srcID, runID, urlAidesAP12, ".csv")
	if err != nil {
		return fail(err)
	}
	entries12, err := loadArtoisPicardieCSV(f12.Path, "12e")
	if err != nil {
		return fail(fmt.Errorf("12e programme : %w", err))
	}

	if err := loadAndInsert(ctx, pool, "ARTOIS_PICARDIE", append(entries1011, entries12...), srcID); err != nil {
		return fail(err)
	}
	arch.EndRun(ctx, runID, "SUCCESS", map[string]any{"aides_10e_11e": len(entries1011), "aides_12e": len(entries12)}, "")
	fmt.Printf("  Aides Artois-Picardie : %d (10e-11e programme) + %d (12e programme)\n", len(entries1011), len(entries12))
	return nil
}

// IngestAidesRhinMeuse charge le bilan consolidé des aides publié par
// l'agence de l'eau Rhin-Meuse.
func IngestAidesRhinMeuse(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive) error {
	srcID, err := arch.EnsureSource(ctx, SourceAidesRhinMeuse)
	if err != nil {
		return err
	}
	runID, err := arch.StartRun(ctx, srcID, ConnectorVersionAides)
	if err != nil {
		return err
	}
	fail := func(err error) error {
		arch.EndRun(ctx, runID, "FAILED", nil, err.Error())
		return err
	}

	f, err := arch.Fetch(ctx, srcID, runID, urlAidesRM, ".xlsx")
	if err != nil {
		return fail(err)
	}
	entries, err := loadAidesRhinMeuse(f.Path)
	if err != nil {
		return fail(err)
	}

	if err := loadAndInsert(ctx, pool, "RHIN_MEUSE", entries, srcID); err != nil {
		return fail(err)
	}
	arch.EndRun(ctx, runID, "SUCCESS", map[string]any{"aides": len(entries)}, "")
	fmt.Printf("  Aides Rhin-Meuse : %d\n", len(entries))
	return nil
}
