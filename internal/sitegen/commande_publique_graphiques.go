package sitegen

// Les chiffres du dossier « La commande publique et les aides aux entreprises,
// 2017-2027 » (docs/commande-publique-aides-2017-2027-donnees.md).
//
// Les recensements de la commande publique et les estimations des aides ne sont
// pas dans la base : ils sont recopiés ici depuis les documents que les faits du
// dossier relisent (internal/dossiers/commande_publique.go). Les exonérations et
// les dépenses fiscales sont lues dans la base. Les agrégats sur les données
// essentielles (plus de deux millions de lignes) sont calculés dans le dossier,
// pas à la construction du site.
//
// Commande publique et aides ne sont jamais additionnées, ni dans un dessin ni
// dans un tableau.

import (
	"context"
	"fmt"
	"html/template"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// procurementCensus : le recensement de l'OECP, en milliards d'euros et en
// nombre de marchés. Method distingue les trois régimes qui ne se comparent pas.
var procurementCensus = []struct {
	Year     int
	Billions float64
	Markets  string
	Method   int // 0 : plus de 90 000 € HT ; 1 : 40 000 € HT ; 2 : annonce
}{
	{2017, 89.337, "163 519", 0},
	{2018, 100.834, "153 324", 0},
	{2019, 110.816, "170 764", 0},
	{2020, 111.399, "169 060", 0},
	{2021, 151.793, "185 766", 0},
	{2022, 160.267, "235 629", 0},
	{2023, 170.658, "243 731", 0},
	{2024, 233.3, "223 383", 1},
	{2025, 270, "plus de 252 000", 2},
}

var procurementMethods = []string{
	"Contrats de plus de 90 000 € HT",
	"40 000 € HT et plus, données essentielles",
	"Ordre de grandeur annoncé",
}

const sourceProcurement = "Sénat, rapport n° 830 (2017-2023) ; OECP, chiffres 2024, relayés par Seban avocats ; " +
	"ministère de l'économie, communiqué du 18 novembre 2026 (2025)."

// smeShares : la part des PME dans les marchés recensés, en %. Zéro en nombre
// veut dire que le chiffre n'est pas repris par la source.
var smeShares = []struct {
	Year          string
	Count, Amount float64
	CountLabel    string
	Source        string
}{
	{"2017", 57.5, 29.4, "57,5 %", "Sénat, rapport n° 530"},
	{"2019", 60, 30, "plus de 60 %", "audition à l'Assemblée"},
	{"2023", 0, 27.2, "non repris", "Sénat, rapport n° 830"},
	{"2024", 60, 25, "60 %", "Seban avocats"},
}

// aidEstimates : les estimations publiées des aides aux entreprises. Series
// distingue les périmètres restreints, les périmètres larges et les aides
// d'État au sens européen.
var aidEstimates = []struct {
	Label    string
	Year     string
	Billions float64
	Series   int
}{
	{"IGF, sans allègements généraux", "2022", 88, 1},
	{"HCSP, note d'analyse", "2023", 112, 1},
	{"Sénat, sens strict", "2023", 108, 1},
	{"Sénat, sens large", "2023", 211, 2},
	{"HCSP, périmètre 1", "2023", 82, 1},
	{"HCSP, périmètre 2", "2023", 187, 2},
	{"Annexe au PLF 2027, socle", "2024", 59.8, 1},
	{"Annexe au PLF 2027, élargi", "2024", 166.1, 2},
	{"Commission européenne, aides d'État", "2022", 44.79, 3},
	{"Commission européenne, aides d'État", "2023", 36.43, 3},
	{"Commission européenne, aides d'État", "2024", 34.18, 3},
}

type horizontalBar struct {
	Label, Value string
	Length       float64
	Series       int // 1 à 3 : identité d'une série, jamais un rang
}

// horizontalBars : des barres couchées depuis zéro, sur une seule échelle, en
// HTML pour suivre la largeur de l'écran (le libellé passe au-dessus de sa
// barre sur un téléphone). Une barre de longueur nulle ne garde que son
// libellé et sa valeur écrite.
func horizontalBars(rows []horizontalBar, aria string) string {
	var top float64
	for _, r := range rows {
		top = max(top, r.Length)
	}
	if top <= 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<ul class="barres-h" aria-label="%s">`, esc(aria))
	for _, r := range rows {
		fmt.Fprintf(&b, `<li><span class="quoi">%s</span><span class="piste">`, esc(r.Label))
		if r.Length > 0 {
			// 7 rem réservés à la valeur, pour que la plus longue barre tienne.
			fmt.Fprintf(&b, `<i class="s%d" style="width:calc((100%% - 7rem) * %.4f)"></i>`, r.Series, r.Length/top)
		}
		fmt.Fprintf(&b, `<b>%s</b></span></li>`, esc(r.Value))
	}
	b.WriteString(`</ul>`)
	return b.String()
}

func procurementChart() string {
	series := make([]chartSeries, len(procurementMethods))
	for i, label := range procurementMethods {
		series[i] = chartSeries{Label: label, Values: map[int]float64{}}
	}
	var years []int
	var table strings.Builder
	table.WriteString(`<table><thead><tr><th>Année</th><th class="r">Md€</th><th class="r">Marchés</th><th>Méthode</th></tr></thead><tbody>`)
	for _, c := range procurementCensus {
		years = append(years, c.Year)
		series[c.Method].Values[c.Year] = c.Billions
		fmt.Fprintf(&table, `<tr><td>%d</td><td class="r">%s</td><td class="r">%s</td><td>%s</td></tr>`,
			c.Year, esc(Decimal(c.Billions, 1)), esc(c.Markets), esc(procurementMethods[c.Method]))
	}
	table.WriteString(`</tbody></table>`)
	return figure{
		Title: "La commande publique recensée",
		Note: "Montant des marchés recensés, en milliards d'euros courants. Les couleurs signalent trois méthodes : " +
			"les barres de couleurs différentes ne se comparent pas directement.",
		Source: sourceProcurement,
		Body:   stackedBars(years, series, billionsOne, plainTick),
		Legend: procurementMethods,
		Table:  table.String(),
	}.html()
}

func smeChart() string {
	var rows []horizontalBar
	var table strings.Builder
	table.WriteString(`<table><thead><tr><th>Année</th><th class="r">En nombre</th><th class="r">En montant</th><th>Source</th></tr></thead><tbody>`)
	for _, s := range smeShares {
		rows = append(rows,
			horizontalBar{Label: s.Year + ", part des marchés", Value: s.CountLabel, Length: s.Count, Series: 1},
			horizontalBar{Label: s.Year + ", part du montant", Value: percentOne(s.Amount), Length: s.Amount, Series: 2})
		fmt.Fprintf(&table, `<tr><td>%s</td><td class="r">%s</td><td class="r">%s</td><td>%s</td></tr>`,
			esc(s.Year), esc(s.CountLabel), esc(percentOne(s.Amount)), esc(s.Source))
	}
	table.WriteString(`</tbody></table>`)
	return figure{
		Title: "La part des petites et moyennes entreprises",
		Note: "En % des marchés recensés, en nombre puis en montant. Les années manquantes n'ont pas de chiffre " +
			"dans les sources consultées ; le champ du recensement a changé en 2024.",
		Source: "OECP, d'après le Sénat (2017, 2023), la direction des affaires juridiques (2019) et Seban avocats (2024).",
		Body:   horizontalBars(rows, "Part des PME dans les marchés publics, en nombre et en montant"),
		Legend: []string{"En nombre de marchés", "En montant"},
		Table:  table.String(),
	}.html()
}

func aidEstimatesChart() string {
	var rows []horizontalBar
	var table strings.Builder
	table.WriteString(`<table><thead><tr><th>Estimation</th><th class="r">Données de</th><th class="r">Md€</th></tr></thead><tbody>`)
	for _, e := range aidEstimates {
		label := e.Label
		if e.Series == 3 {
			label = "Aides d'État, Commission"
		}
		rows = append(rows, horizontalBar{Label: label + " (" + e.Year + ")", Value: Decimal(e.Billions, 0),
			Length: e.Billions, Series: e.Series})
		fmt.Fprintf(&table, `<tr><td>%s</td><td class="r">%s</td><td class="r">%s</td></tr>`,
			esc(e.Label), esc(e.Year), esc(Decimal(e.Billions, 1)))
	}
	table.WriteString(`</tbody></table>`)
	return figure{
		Title: "Aides aux entreprises : le total dépend du périmètre",
		Note: "Milliards d'euros. Chaque barre est une estimation distincte, avec son périmètre et son année : " +
			"elles ne s'additionnent pas et ne forment pas une série.",
		Source: "IGF (2024) et HCSP (2025) d'après le HCSP ; Sénat, rapport n° 808 ; HCSP (juillet 2026) ; annexe au " +
			"PLF 2027 ; Commission européenne, State aid Scoreboard 2023 à 2025.",
		Body:   horizontalBars(rows, "Estimations publiées des aides aux entreprises"),
		Legend: []string{"Périmètre restreint", "Périmètre large", "Aides d'État au sens européen"},
		Table:  table.String(),
	}.html()
}

const exemptionsByYear = `SELECT annee::int, (sum(montant_eur) / 1e9)::float8
	FROM core.exoneration_cotisation GROUP BY annee`

// businessTaxExpenditures : les dépenses fiscales dont le bénéficiaire est une
// entreprise, au dernier millésime publié pour chaque année, séparées selon
// qu'il s'agit d'une exécution ou d'une prévision.
const businessTaxExpenditures = `SELECT annee::int, (sum(montant_eur) / 1e9)::float8
	FROM derived.depense_fiscale_retenue
	WHERE nature = 'ENTREPRISES' AND stade = $1 AND annee >= 2018
	GROUP BY annee`

// publicProcurementFigures compose la partie « Les chiffres » du dossier.
func publicProcurementFigures(ctx context.Context, pool *pgxpool.Pool) (template.HTML, error) {
	exemptions, err := annualSeries(ctx, pool, "Exonérations de cotisations", exemptionsByYear)
	if err != nil {
		return "", err
	}
	executed, err := annualSeries(ctx, pool, "Exécution", businessTaxExpenditures, "EXECUTION")
	if err != nil {
		return "", err
	}
	forecast, err := annualSeries(ctx, pool, "Prévision", businessTaxExpenditures, "PREVISION")
	if err != nil {
		return "", err
	}

	years := yearsOf([]chartSeries{exemptions}, studyStart)
	exemptionsFigure := figure{
		Title: "Les exonérations de cotisations",
		Note: "Secteur privé, milliards d'euros courants. Jusqu'en 2018, le total comprend le crédit d'impôt pour " +
			"la compétitivité et l'emploi (CICE).",
		Source: "URSSAF.",
		Body:   stackedBars(years, []chartSeries{exemptions}, billionsOne, plainTick),
		Table:  yearTable(years, []chartSeries{exemptions}, billionsOne),
	}.html()

	var taxYears []int
	for y := 2018; y <= 2027; y++ {
		if executed.Values[y] > 0 || forecast.Values[y] > 0 {
			taxYears = append(taxYears, y)
		}
	}
	var taxTable strings.Builder
	taxTable.WriteString(`<table><thead><tr><th>Année</th><th class="r">Md€</th><th>Stade</th></tr></thead><tbody>`)
	for _, y := range taxYears {
		v, stage := executed.Values[y], "exécution"
		if v == 0 {
			v, stage = forecast.Values[y], "prévision"
		}
		fmt.Fprintf(&taxTable, `<tr><td>%d</td><td class="r">%s</td><td>%s</td></tr>`, y, esc(Decimal(v, 1)), stage)
	}
	taxTable.WriteString(`</tbody></table>`)
	expenditureFigure := figure{
		Title: "Les dépenses fiscales des entreprises",
		Note: "Milliards d'euros courants, CICE compris. La baisse depuis 2019 vient d'abord de la disparition " +
			"progressive du CICE, remplacé par des allègements de cotisations.",
		Source: "Annexes « Voies et moyens » aux projets de loi de finances ; bénéficiaires d'après le PLF 2023.",
		Body:   stackedBars(taxYears, []chartSeries{executed, forecast}, billionsOne, plainTick),
		Legend: []string{executed.Label, forecast.Label},
		Table:  taxTable.String(),
	}.html()

	return template.HTML(`<div class="graphiques">` + procurementChart() + smeChart() + aidEstimatesChart() +
		exemptionsFigure + expenditureFigure + `</div>`), nil
}

// publicProcurementEvolutions : l'encart « En bref », de 2017 à la dernière
// année comparable de chaque série.
func publicProcurementEvolutions(ctx context.Context, pool *pgxpool.Pool) ([]Evolution, error) {
	evolution := func(label, source string, thenYear int, then float64, nowYear int, now float64) Evolution {
		return Evolution{
			Label: label, Source: source,
			Change: changeText(then, now, byRatio, billionsOne),
			Then:   EvolutionEnd{thenYear, billionsOne(then)},
			Now:    EvolutionEnd{nowYear, billionsOne(now)},
		}
	}
	// 2023, dernière année du recensement à méthode constante.
	first, last := procurementCensus[0], procurementCensus[0]
	for _, c := range procurementCensus {
		if c.Method == first.Method {
			last = c
		}
	}
	out := []Evolution{evolution("Commande publique recensée, à méthode constante",
		"contrats de plus de 90 000 € HT, OECP", first.Year, first.Billions, last.Year, last.Billions)}

	for _, m := range []struct {
		label, source, query string
		args                 []any
	}{
		{"Exonérations de cotisations (aides et allègements)", "URSSAF, secteur privé", exemptionsByYear, nil},
		{"Dépenses fiscales des entreprises, exécution", "Voies et moyens", businessTaxExpenditures, []any{"EXECUTION"}},
	} {
		s, err := annualSeries(ctx, pool, m.label, m.query, m.args...)
		if err != nil {
			return nil, err
		}
		years := yearsOf([]chartSeries{s}, studyStart)
		if len(years) < 2 {
			continue
		}
		a, z := years[0], years[len(years)-1]
		out = append(out, evolution(m.label, m.source, a, s.Values[a], z, s.Values[z]))
	}
	return out, nil
}
