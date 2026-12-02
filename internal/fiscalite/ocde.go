package fiscalite

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/faits-politiques/faits-politiques/internal/archive"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const sdmxOCDE = "https://sdmx.oecd.org/public/rest/data/"

// urlOCDE compose une requête SDMX : une clé par dimension, vide pour « toutes ».
func urlOCDE(dataset string, key []string, startYear int) string {
	return fmt.Sprintf("%s%s/%s?startPeriod=%d&format=csvfilewithlabels", sdmxOCDE, dataset, strings.Join(key, "."), startYear)
}

// Juridictions de contrepartie retenues pour le CbCR : la France, ses grands
// voisins, et les juridictions que la littérature et les listes désignent
// comme centres de profits. Toutes les juridictions pour tous les sièges
// dépasseraient la centaine de mégaoctets pour un usage qui n'en demande
// qu'une vingtaine. WXD = reste du monde (tout l'étranger du siège, total
// qui permet les parts) ; STLS = entités apatrides (sans résidence fiscale).
var cbcrCounterparts = []string{
	"FRA", "DEU", "ITA", "ESP", "GBR", "USA", "JPN", "CHN",
	"IRL", "LUX", "NLD", "BEL", "CHE", "MLT", "CYP", "HUN", "SGP", "HKG", "PRI",
	"BMU", "CYM", "VGB", "BHS", "JEY", "GGY", "IMN", "CAN", "MEX", "IND", "BRA", "KOR", "AUS", "POL",
	"WXD", "STLS",
}

// chomageCountries : les dix États membres comparés dans l'étude sur la fiscalité
// (l'OCDE ne publie pas de moyenne de l'Union européenne pour ce modèle).
var chomageCountries = []string{"FRA", "DEU", "ITA", "ESP", "BEL", "NLD", "AUT", "SWE", "DNK", "POL"}

// Mesures CbCR conservées : les montants et effectifs. Les distributions de
// taux effectifs (percentiles) et les comptages d'activités sont écartés.
var cbcrMeasures = map[string]bool{
	"PROFIT": true, "PROFIT_ADJ": true, "TAX_PAID": true, "TAX_ACCRUED": true, "EMPLOYEES": true,
	"TOT_REV": true, "RPR": true, "UPR": true, "ASSETS": true, "EARNINGS": true,
	"STATED_CAPITAL": true, "ENTITIES_COUNT": true, "CBCR_COUNT": true, "ACT_HOLDING": true, "ACT_IP": true,
}

// ocdeValue lit OBS_VALUE et applique UNIT_MULT quand la colonne existe.
// Chaîne vide : valeur absente, jamais zéro.
func ocdeValue(r map[string]string) (float64, bool, error) {
	s := strings.TrimSpace(r["OBS_VALUE"])
	if s == "" {
		return 0, false, nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false, fmt.Errorf("OBS_VALUE %q", s)
	}
	if m := r["UNIT_MULT"]; m != "" && m != "0" {
		n, err := strconv.Atoi(m)
		if err != nil {
			return 0, false, fmt.Errorf("UNIT_MULT %q", m)
		}
		v *= math.Pow10(n)
	}
	return v, true, nil
}

func IngestOCDEImpotSocietes(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive) error {
	return run(ctx, arch, SourceOCDEImpotSocietes, func(srcID, runID int64) (map[string]any, error) {
		stats := map[string]any{}

		// 1. Déclarations pays par pays : tous les sièges, juridictions retenues.
		u := urlOCDE("OECD.CTP.TPS,DSD_CBCR@DF_CBCRI,1.1",
			[]string{"", strings.Join(cbcrCounterparts, "+"), "A", "", "", "_Z", "TOTAL", "", "", ""}, 2016)
		f, err := arch.Fetch(ctx, srcID, runID, u, ".csv")
		if err != nil {
			return nil, err
		}
		rows, err := readCSV(f.Path)
		if err != nil {
			return nil, err
		}
		type cbcrKey struct{ annee, siege, jur, mesure, groupe string }
		seen := map[cbcrKey]bool{}
		var cbcr [][]any
		for _, r := range rows {
			if !cbcrMeasures[r["MEASURE"]] || r["STATISTICAL_OPERATION"] != "_Z" {
				continue
			}
			v, ok, err := ocdeValue(r)
			if err != nil {
				return nil, fmt.Errorf("CbCR : %w", err)
			}
			if !ok {
				continue
			}
			k := cbcrKey{r["TIME_PERIOD"], r["REF_AREA"], r["COUNTERPART_AREA"], r["MEASURE"], r["PROFIT_GROUPING"]}
			if seen[k] {
				return nil, fmt.Errorf("CbCR : doublon %v (dimension non filtrée)", k)
			}
			seen[k] = true
			annee, err := strconv.Atoi(k.annee)
			if err != nil {
				return nil, fmt.Errorf("CbCR : période %q", k.annee)
			}
			cbcr = append(cbcr, []any{annee, k.siege, k.jur, k.mesure, k.groupe, r["UNIT_MEASURE"], v, f.DocumentID})
		}
		stats["cbcr"] = len(cbcr)

		// 2. Indicateurs par pays : taux légaux, taux effectifs, régimes de
		// propriété intellectuelle. Tous les pays couverts.
		var pays [][]any
		type countryKey struct{ pays, annee, ind, var_ string }
		seenCountries := map[countryKey]bool{}
		addCountryRow := func(r map[string]string, ind, variante string, doc int64, texteAdmis bool) error {
			annee, err := strconv.Atoi(r["TIME_PERIOD"])
			if err != nil {
				return fmt.Errorf("période %q", r["TIME_PERIOD"])
			}
			k := countryKey{r["REF_AREA"], r["TIME_PERIOD"], ind, variante}
			if seenCountries[k] {
				return fmt.Errorf("doublon %v", k)
			}
			brut := strings.TrimSpace(r["OBS_VALUE"])
			if brut == "" {
				return nil
			}
			var valeur, texte any
			unite := r["UNIT_MEASURE"]
			if n, err := strconv.ParseFloat(strings.TrimSuffix(brut, "%"), 64); err == nil {
				valeur = n
				if strings.HasSuffix(brut, "%") {
					unite = "PT"
				}
			} else if texteAdmis {
				texte = brut
			} else {
				return fmt.Errorf("%s : valeur non numérique %q", ind, brut)
			}
			seenCountries[k] = true
			pays = append(pays, []any{k.pays, annee, ind, variante, valeur, texte, nullable(unite), doc})
			return nil
		}

		queries := []struct {
			label string
			url   string
			parse func(r map[string]string, doc int64) error
		}{
			{"taux légaux", urlOCDE("OECD.CTP.TPS,DSD_TAX_CIT@DF_CIT,", make([]string, 9), 2000),
				func(r map[string]string, doc int64) error {
					return addCountryRow(r, "CIT."+r["MEASURE"], r["TARGETING"]+"."+r["SECTOR"], doc, false)
				}},
			{"taux effectifs", urlOCDE("OECD.CTP.TPS,DSD_ETR@DF_ETR_BASELINE,", []string{"", "A", "EATR+EMTR", "", "BASELINE", "", "", ""}, 2017),
				func(r map[string]string, doc int64) error {
					return addCountryRow(r, "ETR."+r["MEASURE"], r["ETR_SCENARIO"]+"."+r["ETR_TAX_TYPE"]+"."+r["REGIME"], doc, false)
				}},
			{"régimes PI", urlOCDE("OECD.CTP.TPS,DSD_QDD_IPR@DF_QDD_IPR,", make([]string, 4), 2017),
				func(r map[string]string, doc int64) error {
					return addCountryRow(r, "IPR."+r["MEASURE"], r["REGIME"], doc, true)
				}},
			// Taux de remplacement net en cas de chômage : revenu disponible du ménage
			// au chômage, en pourcentage de celui qu'il avait en emploi. Un seul cas type
			// (personne seule, sans enfant, salaire moyen, avec les aides sous condition de
			// ressources auxquelles elle a droit), à trois moments : 2 mois, 12 mois et
			// 5 ans de chômage. Les modèles de l'OCDE, pas des allocataires réels.
			{"taux de remplacement du chômage", urlOCDE("OECD.ELS.JAI,DSD_TAXBEN_NRR@DF_NRR,1.0",
				[]string{strings.Join(chomageCountries, "+"), "NHIDU", "", "S_C0", "", "AW100", "_Z", "M2+M12+M60", "YES", "YES", ""}, 2017),
				func(r map[string]string, doc int64) error {
					return addCountryRow(r, "NRR."+r["MEASURE"], r["HOUSEHOLD_TYPE"]+"."+r["INCOME_PREV"]+"."+r["UNEMP_DURATION"], doc, false)
				}},
		}
		for _, q := range queries {
			f, err := arch.Fetch(ctx, srcID, runID, q.url, ".csv")
			if err != nil {
				return nil, fmt.Errorf("%s : %w", q.label, err)
			}
			rows, err := readCSV(f.Path)
			if err != nil {
				return nil, fmt.Errorf("%s : %w", q.label, err)
			}
			if len(rows) == 0 {
				return nil, fmt.Errorf("%s : réponse vide", q.label)
			}
			for _, r := range rows {
				if err := q.parse(r, f.DocumentID); err != nil {
					return nil, fmt.Errorf("%s : %w", q.label, err)
				}
			}
		}
		stats["indicateurs_pays"] = len(pays)

		tx, err := pool.Begin(ctx)
		if err != nil {
			return nil, err
		}
		defer tx.Rollback(ctx)
		if _, err := tx.Exec(ctx, `
			CREATE TEMP TABLE tmp_cbcr_agregat (
				annee smallint, siege text, juridiction text, mesure text,
				groupe_profit text, unite text, valeur numeric, document_id bigint
			) ON COMMIT DROP;
			CREATE TEMP TABLE tmp_fiscalite_pays (
				pays text, annee smallint, indicateur text, variante text,
				valeur numeric, valeur_texte text, unite text, document_id bigint
			) ON COMMIT DROP`); err != nil {
			return nil, err
		}
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"tmp_cbcr_agregat"},
			[]string{"annee", "siege", "juridiction", "mesure", "groupe_profit", "unite", "valeur", "document_id"},
			pgx.CopyFromRows(cbcr)); err != nil {
			return nil, err
		}
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"tmp_fiscalite_pays"},
			[]string{"pays", "annee", "indicateur", "variante", "valeur", "valeur_texte", "unite", "document_id"},
			pgx.CopyFromRows(pays)); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `
			MERGE INTO core.cbcr_agregat AS tgt
			USING tmp_cbcr_agregat AS src
			     ON tgt.annee = src.annee AND tgt.siege = src.siege AND tgt.juridiction = src.juridiction
			    AND tgt.mesure = src.mesure AND tgt.groupe_profit = src.groupe_profit
			WHEN MATCHED AND (tgt.unite, tgt.valeur, tgt.document_id) IS DISTINCT FROM (src.unite, src.valeur, src.document_id)
			THEN UPDATE SET unite = src.unite, valeur = src.valeur, document_id = src.document_id
			WHEN NOT MATCHED BY TARGET THEN
			     INSERT (annee, siege, juridiction, mesure, groupe_profit, unite, valeur, document_id)
			     VALUES (src.annee, src.siege, src.juridiction, src.mesure, src.groupe_profit, src.unite,
			             src.valeur, src.document_id)
			WHEN NOT MATCHED BY SOURCE THEN DELETE`); err != nil {
			return nil, fmt.Errorf("fusion cbcr_agregat : %w", err)
		}
		if _, err := tx.Exec(ctx, `
			MERGE INTO core.fiscalite_pays AS tgt
			USING tmp_fiscalite_pays AS src
			     ON tgt.pays = src.pays AND tgt.annee = src.annee AND tgt.indicateur = src.indicateur
			    AND tgt.variante = src.variante
			WHEN MATCHED AND (tgt.valeur, tgt.valeur_texte, tgt.unite, tgt.document_id)
			     IS DISTINCT FROM (src.valeur, src.valeur_texte, src.unite, src.document_id)
			THEN UPDATE SET valeur = src.valeur, valeur_texte = src.valeur_texte,
			     unite = src.unite, document_id = src.document_id
			WHEN NOT MATCHED BY TARGET THEN
			     INSERT (pays, annee, indicateur, variante, valeur, valeur_texte, unite, document_id)
			     VALUES (src.pays, src.annee, src.indicateur, src.variante, src.valeur, src.valeur_texte,
			             src.unite, src.document_id)
			WHEN NOT MATCHED BY SOURCE THEN DELETE`); err != nil {
			return nil, fmt.Errorf("fusion fiscalite_pays : %w", err)
		}
		return stats, tx.Commit(ctx)
	})
}

var composantesIDE = map[string]string{
	"T_D4P_F":   "TOTAL",
	"T_D42S_F5": "DIVIDENDES",
	"T_D43S_F5": "BENEFICES_REINVESTIS",
	"T_D4S_F5":  "REVENUS_ACTIONS",
	"T_D4Q_FL":  "INTERETS",
}

var entitesIDE = map[string]string{"ALL": "TOUTES", "RSP": "SPE", "ROU": "HORS_SPE"}

// IngestOCDEIDE charge les revenus des investissements directs de la France,
// pays de contrepartie par pays de contrepartie, entrants (versés par les
// filiales en France à leurs investisseurs étrangers) et sortants.
func IngestOCDEIDE(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive) error {
	return run(ctx, arch, SourceOCDEIDE, func(srcID, runID int64) (map[string]any, error) {
		u := urlOCDE("OECD.DAF.INV,DSD_FDI@DF_FDI_INC_CTRY,1.0",
			[]string{"FRA", "", "", "", "NET_FDI", "", "D", "S1", "", "IMC", "_T", "A", ""}, 2013)
		f, err := arch.Fetch(ctx, srcID, runID, u, ".csv")
		if err != nil {
			return nil, err
		}
		rows, err := readCSV(f.Path)
		if err != nil {
			return nil, err
		}
		type key struct{ annee, cp, dir, comp, ent, unite string }
		seen := map[key]bool{}
		var outRows [][]any
		for _, r := range rows {
			comp, ok := composantesIDE[r["MEASURE"]]
			if !ok {
				return nil, fmt.Errorf("composante inconnue %q", r["MEASURE"])
			}
			ent, ok := entitesIDE[r["TYPE_ENTITY"]]
			if !ok {
				return nil, fmt.Errorf("type d'entité inconnu %q", r["TYPE_ENTITY"])
			}
			dir := map[string]string{"DI": "ENTRANT", "DO": "SORTANT"}[r["MEASURE_PRINCIPLE"]]
			if dir == "" {
				return nil, fmt.Errorf("principe %q", r["MEASURE_PRINCIPLE"])
			}
			// USD_EXC : converti en dollars ; RC : monnaie déclarée (euros
			// pour la France), qu'on nomme par son code.
			unite := r["CURRENCY"]
			if unite == "" {
				return nil, fmt.Errorf("devise absente")
			}
			v, ok, err := ocdeValue(r)
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
			annee, err := strconv.Atoi(r["TIME_PERIOD"])
			if err != nil {
				return nil, fmt.Errorf("période %q", r["TIME_PERIOD"])
			}
			k := key{r["TIME_PERIOD"], r["COUNTERPART_AREA"], dir, comp, ent, unite}
			if seen[k] {
				return nil, fmt.Errorf("doublon %v", k)
			}
			seen[k] = true
			outRows = append(outRows, []any{"FRA", annee, k.cp, dir, comp, ent, unite, v, f.DocumentID})
		}
		if len(outRows) < 10000 {
			return nil, fmt.Errorf("%d lignes seulement", len(outRows))
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			return nil, err
		}
		defer tx.Rollback(ctx)

		// Seule la France comme pays déclarant est chargée par ce connecteur ;
		// un autre pays déclarant, une fois chargé, ne doit pas être touché ici.
		if _, err := tx.Exec(ctx, `
			CREATE OR REPLACE TEMPORARY VIEW ide_revenu_fra AS
			SELECT * FROM core.ide_revenu WHERE pays_declarant = 'FRA'
			WITH LOCAL CHECK OPTION`); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `
			CREATE TEMP TABLE tmp_ide_revenu (
				pays_declarant text, annee smallint, contrepartie text, direction text,
				composante text, type_entite text, unite text, valeur numeric, document_id bigint
			) ON COMMIT DROP`); err != nil {
			return nil, err
		}
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"tmp_ide_revenu"},
			[]string{"pays_declarant", "annee", "contrepartie", "direction", "composante", "type_entite", "unite", "valeur", "document_id"},
			pgx.CopyFromRows(outRows)); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `
			MERGE INTO ide_revenu_fra AS tgt
			USING tmp_ide_revenu AS src
			     ON tgt.pays_declarant = src.pays_declarant AND tgt.annee = src.annee
			    AND tgt.contrepartie = src.contrepartie AND tgt.direction = src.direction
			    AND tgt.composante = src.composante AND tgt.type_entite = src.type_entite AND tgt.unite = src.unite
			WHEN MATCHED AND (tgt.valeur, tgt.document_id) IS DISTINCT FROM (src.valeur, src.document_id)
			THEN UPDATE SET valeur = src.valeur, document_id = src.document_id
			WHEN NOT MATCHED BY TARGET THEN
			     INSERT (pays_declarant, annee, contrepartie, direction, composante, type_entite, unite, valeur, document_id)
			     VALUES (src.pays_declarant, src.annee, src.contrepartie, src.direction, src.composante,
			             src.type_entite, src.unite, src.valeur, src.document_id)
			WHEN NOT MATCHED BY SOURCE THEN DELETE`); err != nil {
			return nil, fmt.Errorf("fusion ide_revenu : %w", err)
		}
		return map[string]any{"lignes": len(outRows)}, tx.Commit(ctx)
	})
}
