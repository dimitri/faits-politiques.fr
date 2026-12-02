package macro

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/faits-politiques/faits-politiques/internal/archive"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Les postes de recettes fiscales et sociales publiés par Eurostat pour la
// France, de 1995 à aujourd'hui, pour l'ensemble des administrations publiques
// (S13) et pour chacun de ses trois ensembles : administration centrale,
// administrations locales, administrations de sécurité sociale. Un impôt y est
// compté dans l'ensemble qui le reçoit — la TVA partagée aussi.
//
// Pourquoi une table dédiée plutôt que 93 entrées dans ref.macro_serie : cette
// dernière est éditoriale — chaque série y porte une définition écrite à la
// main, qui explique ce qu'elle mesure et ce qu'elle ne mesure pas. Quatre-
// vingt-treize postes ne sont pas quatre-vingt-treize décisions éditoriales,
// c'est une NOMENCLATURE. Elle se charge telle que la source la publie, avec
// ses libellés, et le travail éditorial porte sur la façon de la lire.
const fiscalQuery = "gov_10a_taxag?format=JSON&lang=FR&geo=FR&unit=MIO_EUR" +
	"&sector=S13&sector=S1311&sector=S1313&sector=S1314"

func IngestTaxRevenue(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive) error {
	srcID, err := arch.EnsureSource(ctx, SourceEurostat)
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

	f, err := arch.Fetch(ctx, srcID, runID, eurostatBase+fiscalQuery, ".json")
	if err != nil {
		return fail(err)
	}
	raw, err := os.ReadFile(f.Path)
	if err != nil {
		return fail(err)
	}

	labels, values, rejectedKey, err := decodeTaxRevenue(raw)
	if err != nil {
		return fail(err)
	}

	refRows := make([][]any, 0, len(labels))
	for code, label := range labels {
		if label == "" {
			label = code
		}
		// Un underscore signale un code composite : D2_D5_D91 n'est pas un
		// impôt mais une addition déjà faite. Le drapeau évite qu'on l'ajoute
		// une seconde fois à ses propres composantes.
		refRows = append(refRows, []any{code, label, strings.Contains(code, "_"), itemDepth(code)})
	}
	valRows := make([][]any, len(values))
	for i, v := range values {
		valRows[i] = []any{v.item, v.sector, v.year, v.value, srcID}
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback(ctx)

	// core.recette_fiscale est TRUNCATÉE (pas de DELETE+COPY, donc hors du
	// motif visé ici) : le TRUNCATE ne déclenche pas les triggers RI ligne
	// par ligne comme le ferait un DELETE, il n'y a donc rien à convertir.
	// Il doit précéder la fusion de ref.poste_fiscal ci-dessous, pour que la
	// FK recette_fiscale.poste -> poste_fiscal.code ne bloque jamais un
	// WHEN NOT MATCHED BY SOURCE THEN DELETE sur un poste disparu.
	if _, err := tx.Exec(ctx, `TRUNCATE core.recette_fiscale`); err != nil {
		return fail(err)
	}

	// MERGE plutôt que DELETE+COPY sur ref.poste_fiscal : l'ancien DELETE
	// (table entière, ce connecteur en est l'unique propriétaire) payait le
	// prix des triggers RI pour l'intégralité de la nomenclature à chaque
	// republication d'Eurostat, changement ou non — une nomenclature qui ne
	// bouge quasiment jamais.
	if _, err := tx.Exec(ctx, `
		CREATE TEMP TABLE tmp_poste_fiscal (
			code text, libelle text, agregat boolean, profondeur smallint
		) ON COMMIT DROP`); err != nil {
		return fail(err)
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"tmp_poste_fiscal"},
		[]string{"code", "libelle", "agregat", "profondeur"},
		pgx.CopyFromRows(refRows)); err != nil {
		return fail(err)
	}
	if _, err := tx.Exec(ctx, `
		MERGE INTO ref.poste_fiscal AS tgt
		USING tmp_poste_fiscal AS src
		ON tgt.code = src.code
		WHEN MATCHED AND (tgt.libelle, tgt.agregat, tgt.profondeur)
		                  IS DISTINCT FROM (src.libelle, src.agregat, src.profondeur) THEN
		    UPDATE SET libelle = src.libelle, agregat = src.agregat, profondeur = src.profondeur
		WHEN NOT MATCHED BY TARGET THEN
		    INSERT (code, libelle, agregat, profondeur)
		    VALUES (src.code, src.libelle, src.agregat, src.profondeur)
		WHEN NOT MATCHED BY SOURCE THEN DELETE`); err != nil {
		return fail(fmt.Errorf("fusion ref.poste_fiscal : %w", err))
	}

	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"core", "recette_fiscale"},
		[]string{"poste", "secteur", "annee", "montant_meur", "source_id"},
		pgx.CopyFromRows(valRows)); err != nil {
		return fail(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fail(err)
	}

	arch.EndRun(ctx, runID, "SUCCESS", map[string]any{
		"lignes_recues":       len(values) + rejectedKey,
		"lignes_chargees":     len(valRows),
		"rejet_cle_illisible": rejectedKey,
		"postes":              len(refRows),
	}, "")
	fmt.Printf("  recettes fiscales : %d postes, %d valeurs\n", len(refRows), len(valRows))
	return nil
}

type taxValue struct {
	item, sector string
	year         int
	value        float64
}

// decodeTaxRevenue lit la réponse JSON-stat : un tableau aplati dont l'indice
// encode la position dans le produit cartésien des dimensions, dans l'ordre de
// « id » et selon les tailles de « size ». Elle rend les libellés des postes,
// les valeurs publiées et le nombre d'indices illisibles.
func decodeTaxRevenue(raw []byte) (items map[string]string, values []taxValue, rejected int, err error) {
	var doc struct {
		ID        []string           `json:"id"`
		Size      []int              `json:"size"`
		Value     map[string]float64 `json:"value"`
		Dimension map[string]struct {
			Category struct {
				Index map[string]int    `json:"index"`
				Label map[string]string `json:"label"`
			} `json:"category"`
		} `json:"dimension"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, nil, 0, fmt.Errorf("réponse Eurostat illisible : %w", err)
	}
	if len(doc.ID) == 0 || len(doc.ID) != len(doc.Size) {
		return nil, nil, 0, fmt.Errorf("dimensions et tailles incohérentes")
	}
	codes := make([][]string, len(doc.ID))
	position := map[string]int{}
	total := 1
	for d, name := range doc.ID {
		position[name] = d
		codes[d] = make([]string, doc.Size[d])
		for code, i := range doc.Dimension[name].Category.Index {
			if i < 0 || i >= doc.Size[d] {
				return nil, nil, 0, fmt.Errorf("dimension %s : indice %d hors taille", name, i)
			}
			codes[d][i] = code
		}
		total *= doc.Size[d]
		if name != "na_item" && name != "sector" && name != "time" && doc.Size[d] != 1 {
			return nil, nil, 0, fmt.Errorf("dimension %s : %d modalités, une seule attendue", name, doc.Size[d])
		}
	}
	for _, name := range []string{"na_item", "sector", "time"} {
		if _, ok := position[name]; !ok {
			return nil, nil, 0, fmt.Errorf("dimension %s absente", name)
		}
	}
	items = map[string]string{}
	itemLabels := doc.Dimension["na_item"].Category.Label
	for _, code := range codes[position["na_item"]] {
		items[code] = itemLabels[code]
	}
	for k, v := range doc.Value {
		i, err := strconv.Atoi(k)
		if err != nil || i < 0 || i >= total {
			rejected++
			continue
		}
		at := make([]string, len(doc.ID))
		for d := len(doc.ID) - 1; d >= 0; d-- {
			at[d] = codes[d][i%doc.Size[d]]
			i /= doc.Size[d]
		}
		year, err := strconv.Atoi(at[position["time"]])
		if err != nil {
			rejected++
			continue
		}
		values = append(values, taxValue{at[position["na_item"]], at[position["sector"]], year, v})
	}
	return items, values, rejected, nil
}

// itemDepth : combien de niveaux le code descend dans la nomenclature.
// D2 vaut 1, D21 vaut 2, D211 vaut 3. Heuristique assumée — la nomenclature SEC
// a des exceptions — qui sert à choisir un niveau de lecture cohérent, jamais à
// reconstituer l'arbre.
func itemDepth(code string) int16 {
	if i := strings.IndexByte(code, '_'); i >= 0 {
		code = code[:i]
	}
	n := 0
	for _, r := range code {
		if r >= '0' && r <= '9' {
			n++
		}
	}
	if n == 0 {
		return 1
	}
	return int16(n)
}
