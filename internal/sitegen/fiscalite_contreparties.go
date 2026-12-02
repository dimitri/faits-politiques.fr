package sitegen

// Ce que les prélèvements financent, pays par pays. Comparer des taux de
// prélèvements sans regarder ce qu'ils servent à payer n'a pas de sens : un
// pays qui prélève davantage peut offrir davantage, ou autrement. Ces figures
// donnent la dépense publique par fonction et deux mesures du niveau des
// droits ; elles ne disent ni la qualité des services ni la couverture réelle.

import (
	"fmt"
	"strings"
)

// counterpartDumbbells compare deux années pour une série de contrepartie.
func (c *fiscalCharts) counterpartDumbbells(title, note, source, code string, scale float64,
	format, tick func(float64) string) string {
	var series []chartSeries
	for _, p := range comparedList {
		s := c.macro(p.label, "contrepartie."+code+"."+p.code)
		for y, v := range s.Values {
			s.Values[y] = v * scale
		}
		series = append(series, s)
	}
	return dumbbellFigure(title, note, source, series, format, tick)
}

// dumbbellFigure compare, pays par pays, la première année de l'étude et la
// dernière année où tous les pays ont une valeur.
func dumbbellFigure(title, note, source string, series []chartSeries, format, tick func(float64) string) string {
	years := yearsOf(series, studyStart)
	if len(years) < 2 || years[0] != studyStart {
		return ""
	}
	first, last := years[0], years[len(years)-1]
	var rows []pairRow
	var table strings.Builder
	fmt.Fprintf(&table, `<table><thead><tr><th>Pays</th><th class="r">%d</th><th class="r">%d</th></tr></thead><tbody>`, first, last)
	for _, s := range series {
		rows = append(rows, pairRow{s.Label, s.Values[first], s.Values[last]})
		fmt.Fprintf(&table, `<tr><td>%s</td><td class="r">%s</td><td class="r">%s</td></tr>`,
			esc(s.Label), esc(format(s.Values[first])), esc(format(s.Values[last])))
	}
	table.WriteString(`</tbody></table>`)
	return figure{
		Title:  title,
		Note:   fmt.Sprintf("%s Point évidé : %d. Point plein : %d. Pays en ordre alphabétique ; l'échelle ne part pas de zéro.", note, first, last),
		Source: source,
		Body:   dumbbells(rows, oneDecimal, tick),
		Table:  table.String(),
	}.html()
}

// counterparts : les trois figures qui accompagnent la comparaison des
// prélèvements, et le tableau des fonctions pour la dernière année commune.
func (c *fiscalCharts) counterparts() string {
	const cofogSource = "Eurostat, dépenses des administrations publiques par fonction (COFOG)."
	parts := []string{
		c.counterpartDumbbells("Ce que les prélèvements financent : la protection sociale",
			"Dépense publique de protection sociale en part du PIB : retraites, maladie et invalidité, chômage, famille, logement, exclusion. Elle dit l'effort consenti, pas le niveau des prestations.",
			cofogSource, "GF10", 1, percentOne, percentTick),
		c.counterpartDumbbells("Ce que les prélèvements financent : la santé",
			"Dépense publique de santé en part du PIB (soins, hôpitaux, médicaments remboursés). Elle ne dit pas la part laissée aux ménages : voir plus bas.",
			cofogSource, "GF07", 1, percentOne, percentTick),
		c.counterpartDumbbells("Le niveau des retraites : pension rapportée au salaire",
			"Pension brute médiane des 65-74 ans, en pourcentage du salaire brut médian des 50-59 ans (taux de remplacement agrégé). Il ne dit pas la durée de vie à la retraite ni l'âge de départ.",
			"Eurostat, enquête sur les revenus et les conditions de vie (indicateur de remplacement agrégé).",
			"taux_remplacement", 100, percentOne, percentTick),
		c.counterpartDumbbells("Le reste à charge en santé",
			"Part des dépenses courantes de santé payée directement par les ménages, sans assurance ni remboursement.",
			"Eurostat, comptes de la santé (financement par les ménages).",
			"reste_a_charge", 1, percentOne, percentTick),
		c.unemploymentReplacement("M2", "Le chômage : ce qui reste du revenu après deux mois",
			"Revenu disponible d'une personne seule au chômage depuis deux mois, en pourcentage de celui qu'elle avait en emploi (salaire moyen, aides sous condition de ressources comprises quand elle y a droit)."),
		c.unemploymentReplacement("M60", "Le chômage : ce qui reste du revenu après cinq ans",
			"Même cas type après cinq ans de chômage : l'assurance chômage est alors épuisée, il ne reste que les aides sous condition de ressources. Zéro : aucune aide pour ce cas."),
		c.functionsTable(),
	}
	return strings.Join(parts, "")
}

// functionsTable : pour chaque pays, ce qui est prélevé et ce que chaque
// fonction coûte, la dernière année où toutes les valeurs existent.
func (c *fiscalCharts) functionsTable() string {
	type col struct{ title, code, source string }
	cols := []col{
		{"Prélèvements obligatoires", "", "prelevements.pib."},
		{"Protection sociale", "GF10", ""},
		{"Vieillesse", "GF1002", ""},
		{"Santé", "GF07", ""},
		{"Maladie et invalidité", "GF1001", ""},
		{"Chômage", "GF1005", ""},
		{"Famille et enfants", "GF1004", ""},
	}
	values := map[string]chartSeries{}
	var all []chartSeries
	for _, p := range comparedList {
		for _, k := range cols {
			code := "contrepartie." + k.code + "." + p.code
			if k.code == "" {
				code = k.source + p.code
			}
			s := c.macro(p.label+" "+k.title, code)
			values[p.code+"|"+k.title] = s
			all = append(all, s)
		}
	}
	years := yearsOf(all, studyStart)
	if len(years) == 0 {
		return ""
	}
	year := years[len(years)-1]
	var b strings.Builder
	b.WriteString(`<table><thead><tr><th>Pays</th>`)
	for _, k := range cols {
		fmt.Fprintf(&b, `<th class="r">%s</th>`, esc(k.title))
	}
	b.WriteString(`</tr></thead><tbody>`)
	for _, p := range comparedList {
		fmt.Fprintf(&b, `<tr><td>%s</td>`, esc(p.label))
		for _, k := range cols {
			fmt.Fprintf(&b, `<td class="r">%s</td>`, esc(percentOne(values[p.code+"|"+k.title].Values[year])))
		}
		b.WriteString(`</tr>`)
	}
	b.WriteString(`</tbody></table>`)
	return fmt.Sprintf(`<figure class="graphique"><figcaption><b>%s</b><span>%s</span></figcaption>`+
		`<div class="scroll">%s</div><p class="source">%s</p></figure>`,
		esc(fmt.Sprintf("Prélèvements et dépenses par fonction en %d, en part du PIB", year)),
		esc("Chaque colonne est une part du PIB. Les fonctions ne s'additionnent pas toutes : la maladie et l'invalidité sont une sous-fonction de la protection sociale, la santé une fonction à part."),
		b.String(),
		esc("Eurostat, comptes nationaux et dépenses des administrations publiques par fonction (COFOG)."))
}

// iso3 : les codes que l'OCDE emploie pour les pays comparés.
var iso3 = map[string]string{
	"DE": "DEU", "AT": "AUT", "BE": "BEL", "DK": "DNK", "ES": "ESP",
	"FR": "FRA", "IT": "ITA", "NL": "NLD", "PL": "POL", "SE": "SWE",
}

// unemploymentReplacement : le taux de remplacement net du chômage, d'après
// les modèles impôts-prestations de l'OCDE. Un cas type, pas les allocataires
// réels ; l'Union à 27 n'y figure pas.
func (c *fiscalCharts) unemploymentReplacement(duration, title, note string) string {
	var series []chartSeries
	for _, p := range comparedList {
		code, ok := iso3[p.code]
		if !ok {
			continue
		}
		series = append(series, c.series(p.label, `SELECT annee::int, valeur::float8 FROM core.fiscalite_pays
			WHERE pays = $1 AND indicateur = 'NRR.NHIDU' AND variante = $2`, code, "S_C0."+"AW100."+duration))
	}
	return dumbbellFigure(title, note+" Personne seule, sans enfant. Les modèles de l'OCDE, pas des allocataires réels ; pas de moyenne de l'Union.",
		"OCDE, modèles impôts-prestations (taux de remplacement net en cas de chômage).", series, percentOne, percentTick)
}
