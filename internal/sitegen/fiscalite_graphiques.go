package sitegen

// Les graphiques et les schémas de l'étude sur la fiscalité 2017-2027, placés
// dans la partie « Les chiffres » de chaque page. Les graphiques se tracent
// depuis la base ; les schémas reprennent des textes cités dans les dossiers.

import (
	"context"
	"fmt"
	"html/template"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

const studyStart = 2017

// annualSeries lit une série (année, valeur).
func annualSeries(ctx context.Context, pool *pgxpool.Pool, label, query string, args ...any) (chartSeries, error) {
	s := chartSeries{Label: label, Values: map[int]float64{}}
	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return s, fmt.Errorf("%s : %w", label, err)
	}
	defer rows.Close()
	for rows.Next() {
		var y int
		var v float64
		if err := rows.Scan(&y, &v); err != nil {
			return s, fmt.Errorf("%s : %w", label, err)
		}
		s.Values[y] = v
	}
	return s, rows.Err()
}

type fiscalCharts struct {
	ctx  context.Context
	pool *pgxpool.Pool
	root string
	err  error
}

func (c *fiscalCharts) series(label, query string, args ...any) chartSeries {
	s, err := annualSeries(c.ctx, c.pool, label, query, args...)
	if err != nil && c.err == nil {
		c.err = err
	}
	return s
}

func (c *fiscalCharts) macro(label, code string) chartSeries {
	return c.series(label, `SELECT annee::int, valeur::float8 FROM core.macro_value WHERE serie_code = $1`, code)
}

// tax rend un poste en milliards d'euros pour un ensemble public.
func (c *fiscalCharts) tax(label, item, sector string) chartSeries {
	return c.series(label, `SELECT annee::int, (montant_meur / 1000)::float8 FROM core.recette_fiscale
		WHERE poste = $1 AND secteur = $2`, item, sector)
}

// taxShareOfGDP rend un poste en part du PIB.
func (c *fiscalCharts) taxShareOfGDP(label, item string) chartSeries {
	return c.series(label, `SELECT r.annee::int, (100 * r.montant_meur / v.valeur)::float8
		FROM core.recette_fiscale r
		JOIN core.macro_value v ON v.serie_code = 'pib.meur' AND v.annee = r.annee
		WHERE r.poste = $1 AND r.secteur = 'S13'`, item)
}

func oneDecimal(v float64) string   { return Decimal(v, 1) }
func percentOne(v float64) string   { return Decimal(v, 1) + " %" }
func billionsOne(v float64) string  { return Decimal(v, 1) + " Md€" }
func plainTick(v float64) string    { return strings.TrimSuffix(Decimal(v, 1), ",0") }
func percentTick(v float64) string  { return plainTick(v) + " %" }
func signedPoints(v float64) string { return map[bool]string{true: "+"}[v > 0] + Decimal(v, 1) }

// fiscalFigures compose la partie « Les chiffres » d'un dossier de l'étude.
func fiscalFigures(ctx context.Context, pool *pgxpool.Pool, topic, root string) (template.HTML, error) {
	c := &fiscalCharts{ctx: ctx, pool: pool, root: root}
	var parts []string
	switch topic {
	case "fiscalite-2017-2027":
		parts = []string{chronologyDiagram(root), c.compulsoryLevies(), c.countries(), c.counterparts(),
			c.debt(), c.balance(), leviesDecomposition()}
	case "fiscalite-menages":
		parts = []string{c.incomeTaxAndContributions(), incomeScaleDiagram()}
	case "fiscalite-trois-budgets":
		parts = []string{c.vatFlowsDiagram(), c.exemptions()}
	case "fiscalite-tva":
		parts = []string{c.vatBySector()}
	case "fiscalite-collectivites":
		parts = []string{replacementDiagram()}
	case "fiscalite-entreprises":
		parts = []string{c.corporateRate(), c.corporateReceipts()}
	case "fiscalite-ecologie":
		parts = []string{c.environmentalTaxes()}
	}
	if c.err != nil {
		return "", c.err
	}
	body := strings.Join(parts, "")
	if body == "" {
		return "", nil
	}
	return template.HTML(`<div class="graphiques">` + body + `</div>`), nil
}

func (c *fiscalCharts) vatBySector() string {
	series := []chartSeries{
		c.tax("État (administration centrale)", "D211", "S1311"),
		c.tax("Sécurité sociale", "D211", "S1314"),
		c.tax("Collectivités", "D211", "S1313"),
	}
	years := yearsOf(series, studyStart)
	return figure{
		Title:  "Qui reçoit la TVA",
		Note:   "Montant reçu par chacun des trois ensembles publics, en milliards d'euros courants. Le dernier exercice est provisoire.",
		Source: "Eurostat, comptes nationaux (taxes du type TVA, par sous-secteur).",
		Body:   stackedBars(years, series, billionsOne, plainTick),
		Legend: []string{series[0].Label, series[1].Label, series[2].Label},
		Table:  yearTable(years, series, billionsOne),
	}.html()
}

func (c *fiscalCharts) compulsoryLevies() string {
	series := []chartSeries{
		c.macro("France", "prelevements.pib.FR"),
		c.macro("Union européenne à 27", "prelevements.pib.EU27_2020"),
	}
	years := yearsOf(series, studyStart)
	return figure{
		Title:  "Prélèvements obligatoires, en part du PIB",
		Note:   "Impôts et cotisations obligatoires, définition d'Eurostat (différente du taux publié par l'Insee). L'échelle ne part pas de zéro. Le dernier exercice est provisoire.",
		Source: "Eurostat, comptes nationaux.",
		Body:   lines(years, series, false, percentOne, percentTick),
		Legend: []string{series[0].Label, series[1].Label},
		Table:  yearTable(years, series, percentOne),
	}.html()
}

// Ordre alphabétique : un graphique de comparaison, pas un palmarès.
var comparedList = []struct{ code, label string }{
	{"DE", "Allemagne"}, {"AT", "Autriche"}, {"BE", "Belgique"}, {"DK", "Danemark"},
	{"ES", "Espagne"}, {"FR", "France"}, {"IT", "Italie"}, {"NL", "Pays-Bas"},
	{"PL", "Pologne"}, {"SE", "Suède"}, {"EU27_2020", "Union à 27"},
}

func (c *fiscalCharts) countries() string {
	var series []chartSeries
	for _, p := range comparedList {
		series = append(series, c.macro(p.label, "prelevements.pib."+p.code))
	}
	years := yearsOf(series, studyStart)
	if len(years) < 2 {
		return ""
	}
	first, last := years[0], years[len(years)-1]
	var rows []pairRow
	var table strings.Builder
	fmt.Fprintf(&table, `<table><thead><tr><th>Pays</th><th class="r">%d</th><th class="r">%d</th></tr></thead><tbody>`, first, last)
	for _, s := range series {
		rows = append(rows, pairRow{s.Label, s.Values[first], s.Values[last]})
		fmt.Fprintf(&table, `<tr><td>%s</td><td class="r">%s</td><td class="r">%s</td></tr>`,
			esc(s.Label), esc(percentOne(s.Values[first])), esc(percentOne(s.Values[last])))
	}
	table.WriteString(`</tbody></table>`)
	return figure{
		Title:  fmt.Sprintf("Prélèvements obligatoires : %d et %d dans dix pays et dans l'Union", first, last),
		Note:   fmt.Sprintf("En part du PIB. Point évidé : %d. Point plein : %d (provisoire). Pays en ordre alphabétique ; l'échelle ne part pas de zéro. Ce taux mesure ce qui est prélevé, pas ce que les ménages reçoivent en contrepartie : les figures suivantes donnent les retraites, la santé et la protection sociale.", first, last),
		Source: "Eurostat, comptes nationaux. Seuls ces pays sont chargés.",
		Body:   dumbbells(rows, oneDecimal, percentTick),
		Table:  table.String(),
	}.html()
}

func (c *fiscalCharts) debt() string {
	s := c.macro("Dette publique", "dette.publique.pib")
	years := yearsOf([]chartSeries{s}, studyStart)
	return figure{
		Title:  "Dette publique, en part du PIB",
		Note:   "Dette de l'ensemble des administrations publiques au sens de Maastricht. Le dernier exercice est provisoire.",
		Source: "Eurostat, comptes nationaux.",
		Body:   signedBars(years, s, percentOne, percentTick),
		Table:  yearTable(years, []chartSeries{s}, percentOne),
	}.html()
}

func (c *fiscalCharts) balance() string {
	s := c.macro("Solde public", "solde.public.pib")
	years := yearsOf([]chartSeries{s}, studyStart)
	return figure{
		Title:  "Solde public, en part du PIB",
		Note:   "Recettes moins dépenses de l'ensemble des administrations publiques : une barre vers le bas est un déficit. Le dernier exercice est provisoire.",
		Source: "Eurostat, comptes nationaux.",
		Body:   signedBars(years, s, percentOne, percentTick),
		Table:  yearTable(years, []chartSeries{s}, percentOne),
	}.html()
}

// leviesDecomposition : Cour des comptes, juin 2023, p. 31, sur les comptes
// nationaux de l'époque (45,1 % en 2017, 45,4 % en 2022).
func leviesDecomposition() string {
	steps := []step{
		{Label: "Recettes spontanées", Value: 2.3},
		{Label: "Mesures votées", Value: -2.0},
		{Label: "Variation du taux", Value: 0.3, Total: true},
	}
	return figure{
		Title: "De 2017 à 2022 : la part des mesures et celle de la conjoncture",
		Note: "Variation du taux de prélèvements obligatoires, en points de PIB, de 45,1 % à 45,4 %. « Recettes spontanées » : " +
			"recettes qui croissent plus vite que le PIB à règles inchangées. Calcul sur les comptes nationaux disponibles en 2023, révisés depuis.",
		Source: "Cour des comptes, La situation et les perspectives des finances publiques, juin 2023, p. 31.",
		Body:   waterfall(steps, signedPoints, plainTick),
		Table: `<table><thead><tr><th>Composante</th><th class="r">Points de PIB</th></tr></thead><tbody>` +
			`<tr><td>Évolution spontanée des recettes</td><td class="r">+2,3</td></tr>` +
			`<tr><td>Mesures nouvelles</td><td class="r">-2,0</td></tr>` +
			`<tr><td>Variation du taux, 2017-2022</td><td class="r">+0,3</td></tr></tbody></table>`,
	}.html()
}

func (c *fiscalCharts) incomeTaxAndContributions() string {
	series := []chartSeries{
		c.taxShareOfGDP("Impôts sur le revenu des ménages, CSG comprise", "D51A"),
		c.taxShareOfGDP("Cotisations obligatoires des salariés", "D613CE"),
	}
	years := yearsOf(series, studyStart-1)
	return figure{
		Title:  "Impôts sur le revenu et cotisations des salariés",
		Note:   "En part du PIB, toutes administrations publiques. En 2018, la hausse de la CSG accompagne la suppression de cotisations salariales. La première série réunit plusieurs impôts : ses variations tiennent aussi aux revenus et à l'emploi. L'échelle ne part pas de zéro ; le dernier exercice est provisoire.",
		Source: "Eurostat, comptes nationaux ; part du PIB : calcul du site.",
		Body:   lines(years, series, false, percentOne, percentTick),
		Legend: []string{series[0].Label, series[1].Label},
		Table:  yearTable(years, series, percentOne),
	}.html()
}

func (c *fiscalCharts) exemptions() string {
	query := `SELECT annee::int, (sum(montant_eur) / 1e9)::float8 FROM core.exoneration_cotisation
		WHERE perimetre = 'SECTEUR_PRIVE_URSSAF' AND (code_mesure = '141') = $1 GROUP BY annee`
	series := []chartSeries{
		c.series("Exonérations de cotisations", query, false),
		c.series("CICE (crédit d'impôt)", query, true),
	}
	// Une année sans CICE vaut zéro, pas une absence de donnée.
	for y := range series[0].Values {
		if _, ok := series[1].Values[y]; !ok {
			series[1].Values[y] = 0
		}
	}
	years := yearsOf(series, 2004)
	return figure{
		Title:  "Exonérations de cotisations du secteur privé, et le CICE à part",
		Note:   "En milliards d'euros courants. Le crédit d'impôt pour la compétitivité et l'emploi (CICE) réduisait l'impôt des employeurs : ce n'était pas une exonération. En 2019, des allègements de cotisations élargis le remplacent. Ces montants ne disent pas ce que l'État compense.",
		Source: "URSSAF, exonérations du secteur privé par mesure (hors fonction publique et régime agricole).",
		Body:   stackedBars(years, series, billionsOne, plainTick),
		Legend: []string{series[0].Label, series[1].Label},
		Table:  yearTable(years, series, billionsOne),
	}.html()
}

func (c *fiscalCharts) corporateRate() string {
	s := c.series("Taux le plus élevé", `SELECT annee::int, valeur::float8 FROM core.fiscalite_pays
		WHERE pays = 'FRA' AND indicateur = 'CIT.CIT' AND variante = 'ST.S1311' AND valeur IS NOT NULL`)
	years := yearsOf([]chartSeries{s}, studyStart-1)
	return figure{
		Title:  "Impôt sur les sociétés : le taux le plus élevé, contributions comprises",
		Note:   "Taux applicable aux plus grands bénéfices, contributions exceptionnelles incluses : les pics de 2017 et de 2025 viennent de ces contributions. Ce n'est pas le taux moyen payé. L'échelle ne part pas de zéro.",
		Source: "OCDE, taux légaux de l'impôt sur les sociétés.",
		Body:   lines(years, []chartSeries{s}, true, percentOne, percentTick),
		Table:  yearTable(years, []chartSeries{s}, percentOne),
	}.html()
}

func (c *fiscalCharts) corporateReceipts() string {
	s := c.tax("Impôts sur les bénéfices des sociétés", "D51B", "S13")
	years := yearsOf([]chartSeries{s}, studyStart-1)
	return figure{
		Title:  "Impôt sur les sociétés : les recettes",
		Note:   "En milliards d'euros courants, toutes administrations publiques. Les recettes dépendent du taux, mais aussi des bénéfices et du calendrier des versements : ce dessin ne mesure pas l'effet de la baisse du taux. Le dernier exercice est provisoire.",
		Source: "Eurostat, comptes nationaux.",
		Body:   signedBars(years, s, billionsOne, plainTick),
		Table:  yearTable(years, []chartSeries{s}, billionsOne),
	}.html()
}

func (c *fiscalCharts) environmentalTaxes() string {
	toBillions := `SELECT annee::int, (valeur / 1000)::float8 FROM core.macro_value WHERE serie_code = $1`
	series := []chartSeries{
		c.series("Énergie", toBillions, "taxes.energie.meur"),
		c.series("Transports", toBillions, "taxes.transports.meur"),
		c.series("Pollutions et ressources", toBillions, "taxes.pollution.meur"),
	}
	years := yearsOf(series, studyStart)
	return figure{
		Title:  "Taxes environnementales, par assiette",
		Note:   "En milliards d'euros courants. La TVA n'en fait pas partie.",
		Source: "Eurostat, taxes environnementales.",
		Body:   stackedBars(years, series, billionsOne, plainTick),
		Legend: []string{series[0].Label, series[1].Label, series[2].Label},
		Table:  yearTable(years, series, billionsOne),
	}.html()
}

// ── Schémas ───────────────────────────────────────────────────────────

// replacementDiagram : qui a perdu quelle ressource, et ce qu'il reçoit à la
// place (docs/tva-collectivites-donnees.md, tableau 1).
func replacementDiagram() string {
	type change struct{ year, lost, got, kind string }
	levels := []struct {
		name    string
		changes []change
	}{
		{"Communes", []change{
			{"2021", "Taxe d'habitation sur les résidences principales", "Part départementale de la taxe foncière, avec un coefficient correcteur", "impôt local"},
			{"2023", "CVAE, pour les communes concernées", "Fraction de TVA", "tva"},
		}},
		{"Intercommunalités", []change{
			{"2021", "Taxe d'habitation sur les résidences principales", "Fraction de TVA", "tva"},
			{"2023", "CVAE", "Fraction de TVA", "tva"},
		}},
		{"Départements", []change{
			{"2021", "Leur part de la taxe foncière sur les propriétés bâties", "Fraction de TVA", "tva"},
			{"2023", "CVAE", "Fraction de TVA", "tva"},
		}},
		{"Régions", []change{
			{"2018", "Dotation globale de fonctionnement (un versement de l'État)", "Fraction de TVA", "tva"},
			{"2021", "Leur part de la CVAE", "Fraction de TVA", "tva"},
		}},
	}
	var b strings.Builder
	b.WriteString(`<div class="schema remplacement">`)
	for _, l := range levels {
		fmt.Fprintf(&b, `<section><h3>%s</h3><ol>`, esc(l.name))
		for _, ch := range l.changes {
			class := "recoit"
			if ch.kind == "tva" {
				class = "recoit tva"
			}
			fmt.Fprintf(&b, `<li><span class="quand">%s</span><span class="perd"><em>ne reçoit plus</em>%s</span>`+
				`<span class="fleche" aria-hidden="true">→</span><span class="%s"><em>reçoit</em>%s</span></li>`,
				ch.year, esc(ch.lost), class, esc(ch.got))
		}
		b.WriteString(`</ol></section>`)
	}
	b.WriteString(`</div>`)
	return figure{
		Title:  "Qui a perdu quelle ressource, et ce qu'il reçoit à la place",
		Note:   "La CVAE est la cotisation sur la valeur ajoutée des entreprises. Une fraction de TVA est une part d'un impôt national, sur laquelle la collectivité ne vote aucun taux.",
		Source: "Lois de finances pour 2017 (art. 149), 2020 (art. 16), 2021 (art. 8) et 2023 (art. 55), Journal officiel.",
		Body:   b.String(),
	}.html()
}

// chronologyDiagram : gouvernements et budgets (dossier d'ensemble, tableaux 2
// et 3). Le mode d'adoption des budgets 2018 à 2022 n'y est pas repris.
func chronologyDiagram(root string) string {
	type event struct{ date, text, kind, url string }
	years := []struct {
		year   string
		events []event
	}{
		{"2017", []event{
			{"janvier", "Budget 2017, daté du 29 décembre 2016 · Bernard Cazeneuve Premier ministre", "", ""},
			{"15 mai", "Édouard Philippe Premier ministre", "gouv", ""},
		}},
		{"2020", []event{{"3 juillet", "Jean Castex Premier ministre", "gouv", ""}}},
		{"2022", []event{
			{"16 mai", "Élisabeth Borne Première ministre", "gouv", ""},
			{"automne", "Budget et budget social 2023 : article 49, alinéa 3", "force", ""},
		}},
		{"2023", []event{{"automne", "Budget 2024 : article 49, alinéa 3", "force", ""}}},
		{"2024", []event{
			{"9 janvier", "Gabriel Attal Premier ministre", "gouv", ""},
			{"5 septembre", "Michel Barnier Premier ministre", "gouv", ""},
			{"2 décembre", "Budget social 2025 : article 49, alinéa 3", "force", ""},
			{"4 décembre", "Motion de censure adoptée (331 voix)", "censure", "/scrutin/an-17-519/"},
			{"13 décembre", "François Bayrou Premier ministre", "gouv", ""},
			{"décembre", "Loi spéciale : les impôts perçus sans budget voté", "speciale", ""},
		}},
		{"2025", []event{
			{"février", "Budgets 2025 : article 49, alinéa 3", "force", ""},
			{"9 septembre", "Sébastien Lecornu Premier ministre", "gouv", ""},
			{"décembre", "Budget social 2026 voté (247 voix contre 232)", "vote", "/scrutin/an-17-4758/"},
			{"décembre", "Loi spéciale", "speciale", ""},
		}},
		{"2026", []event{
			{"janvier", "Budget 2026 : article 49, alinéa 3", "force", ""},
			{"1er octobre", "Projets de budgets 2027 déposés, non votés au 1er décembre", "projet", ""},
		}},
	}
	kinds := map[string]string{"gouv": "Gouvernement", "force": "49.3", "censure": "Censure",
		"speciale": "Loi spéciale", "vote": "Vote", "projet": "Projet"}
	var b strings.Builder
	b.WriteString(`<ol class="schema frise-budgets">`)
	for _, y := range years {
		fmt.Fprintf(&b, `<li><span class="millesime">%s</span><ul>`, y.year)
		for _, e := range y.events {
			fmt.Fprintf(&b, `<li class="%s"><span class="date">%s</span>`, e.kind, esc(e.date))
			if k := kinds[e.kind]; k != "" {
				fmt.Fprintf(&b, `<span class="genre">%s</span>`, esc(k))
			}
			if e.url != "" {
				fmt.Fprintf(&b, `<a href="%s%s">%s</a></li>`, root, e.url, esc(e.text))
			} else {
				fmt.Fprintf(&b, `<span>%s</span></li>`, esc(e.text))
			}
		}
		b.WriteString(`</ul></li>`)
	}
	b.WriteString(`</ol>`)
	return figure{
		Title:  "Gouvernements et budgets, 2017-2026",
		Note:   "Article 49, alinéa 3 : un texte est adopté sans vote, sauf motion de censure. Le mode d'adoption des budgets 2018 à 2022 et du budget social 2024 n'est pas repris ici.",
		Source: "Journal officiel, Conseil constitutionnel, comptes rendus et scrutins de l'Assemblée nationale (détail et liens dans le dossier ci-dessous).",
		Body:   b.String(),
	}.html()
}

// incomeScale : le barème par part des revenus 2025 (loi de finances pour
// 2026). Les taux viennent des lois de finances pour 2016 et 2020.
var incomeScale = []struct{ from, rate float64 }{
	{0, 0}, {11600, 11}, {29579, 30}, {84577, 41}, {181917, 45},
}

// incomeTax applique le barème à un revenu par part, avant toute réduction.
func incomeTax(income float64) float64 {
	var tax float64
	for i, b := range incomeScale {
		to := income
		if i+1 < len(incomeScale) {
			to = min(income, incomeScale[i+1].from)
		}
		if to > b.from {
			tax += (to - b.from) * b.rate / 100
		}
	}
	return tax
}

func incomeScaleDiagram() string {
	const top = 220000.0
	y := func(rate float64) float64 { return marginT + plotH*(1-rate/50) }
	x := func(v float64) float64 { return marginL + plotW*v/top }
	var b strings.Builder
	openSVG(&b, chartH+14, "Barème de l'impôt sur le revenu : taux de chaque tranche et taux moyen selon le revenu par part")
	grid(&b, 0, 50, 10, y, percentTick)
	var marginal strings.Builder
	for i, br := range incomeScale {
		to := top
		if i+1 < len(incomeScale) {
			to = incomeScale[i+1].from
		}
		if i == 0 {
			fmt.Fprintf(&marginal, "M%.1f %.1fH%.1f", x(br.from), y(br.rate), x(to))
		} else {
			fmt.Fprintf(&marginal, "V%.1fH%.1f", y(br.rate), x(to))
		}
		if br.rate > 0 {
			fmt.Fprintf(&b, `<text class="val" x="%.1f" y="%.1f">%s</text>`,
				x((br.from+to)/2), y(br.rate)-7, plainTick(br.rate)+" %")
		}
	}
	fmt.Fprintf(&b, `<path class="trait s1" d="%s"/>`, marginal.String())
	var average strings.Builder
	average.WriteString(fmt.Sprintf("M%.1f %.1f", x(0), y(0)))
	for v := 2000.0; v <= top; v += 2000 {
		fmt.Fprintf(&average, "L%.1f %.1f", x(v), y(100*incomeTax(v)/v))
	}
	fmt.Fprintf(&b, `<path class="trait s2" d="%s"/>`, average.String())
	for _, v := range []float64{0, 50000, 100000, 150000, 200000} {
		fmt.Fprintf(&b, `<text class="an" x="%.1f" y="%.1f">%s</text>`, x(v), chartH-8,
			Count(int(v))+"\u00a0€")
	}
	fmt.Fprintf(&b, `<text class="an" x="%.1f" y="%.1f">revenu imposable pour une part</text>`, marginL+plotW/2, chartH+10)
	closeSVG(&b)
	var table strings.Builder
	table.WriteString(`<table><thead><tr><th class="r">Revenu pour une part</th><th class="r">Impôt</th><th class="r">Taux de la dernière tranche</th><th class="r">Taux moyen</th></tr></thead><tbody>`)
	for _, v := range []float64{15000, 30000, 60000, 100000, 200000} {
		rate := 0.0
		for _, br := range incomeScale {
			if v > br.from {
				rate = br.rate
			}
		}
		fmt.Fprintf(&table, `<tr><td class="r">%s €</td><td class="r">%s €</td><td class="r">%s %%</td><td class="r">%s %%</td></tr>`,
			Count(int(v)), Count(int(incomeTax(v)+0.5)), plainTick(rate), Decimal(100*incomeTax(v)/v, 1))
	}
	table.WriteString(`</tbody></table>`)
	return figure{
		Title: "Barème progressif : taux de chaque tranche et taux moyen",
		Note: "Revenus de 2025. Un taux ne s'applique qu'à la partie du revenu située dans sa tranche : le taux moyen reste inférieur au taux de la dernière tranche atteinte. " +
			"Calcul pour une part, avant la décote, le quotient familial, les réductions et crédits d'impôt et la contribution sur les hauts revenus.",
		Source: "Seuils : loi de finances pour 2026, art. 4 ; taux : lois de finances pour 2016 et pour 2020, art. 2. Taux moyen : calcul du site.",
		Body:   b.String(),
		Legend: []string{"Taux de la tranche", "Taux moyen"},
		Table:  table.String(),
	}.html()
}
