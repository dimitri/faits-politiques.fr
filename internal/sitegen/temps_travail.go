package sitegen

import (
	"cmp"
	"context"
	"fmt"
	"html/template"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Figures of the working-time dossier (docs/temps-travail-donnees.md), read
// from core.working_time. No series is a full-time equivalent.

// workingTimeValues is indexed by series, then country code, then year.
type workingTimeValues map[string]map[string]map[int]float64

func (w workingTimeValues) get(series, geo string, year int) (float64, bool) {
	v, ok := w[series][geo][year]
	return v, ok
}

// ratio divides two series for one country and year. Hours and persons are
// both in thousands, so their quotient is already in hours per person.
func (w workingTimeValues) ratio(num, den, geo string, year int, factor float64) (float64, bool) {
	n, ok1 := w.get(num, geo, year)
	d, ok2 := w.get(den, geo, year)
	if !ok1 || !ok2 || d == 0 {
		return 0, false
	}
	return factor * n / d, true
}

// The countries compared in the tables: France, the European Union and
// neighbours.
var workingTimeCountries = []struct{ code, name string }{
	{"FR", "France"}, {"DE", "Allemagne"}, {"BE", "Belgique"}, {"DK", "Danemark"}, {"ES", "Espagne"},
	{"IT", "Italie"}, {"NL", "Pays-Bas"}, {"PL", "Pologne"}, {"EU27_2020", "Union européenne"},
}

var workingTimeOECD = []struct{ code, name string }{
	{"FRA", "France"}, {"DEU", "Allemagne"}, {"NLD", "Pays-Bas"}, {"ITA", "Italie"}, {"ESP", "Espagne"},
	{"GBR", "Royaume-Uni"}, {"CHE", "Suisse"}, {"USA", "États-Unis"}, {"CAN", "Canada"}, {"JPN", "Japon"},
	{"OECD", "Moyenne OCDE"},
}

// workingTimeTable writes one row per country; a missing value shows as a dash.
func workingTimeTable(headers []string, cells func(geo string) []string) string {
	var b strings.Builder
	b.WriteString(`<div class="scroll"><table><thead><tr><th>Pays</th>`)
	for _, h := range headers {
		fmt.Fprintf(&b, `<th class="num">%s</th>`, esc(h))
	}
	b.WriteString(`</tr></thead><tbody>`)
	for _, c := range workingTimeCountries {
		name := esc(c.name)
		if c.code == "FR" {
			name = "<strong>" + name + "</strong>"
		}
		fmt.Fprintf(&b, `<tr><td>%s</td>`, name)
		for _, v := range cells(c.code) {
			fmt.Fprintf(&b, `<td class="num">%s</td>`, v)
		}
		b.WriteString(`</tr>`)
	}
	b.WriteString(`</tbody></table></div>`)
	return b.String()
}

func cell(v float64, ok bool, format func(float64) string) string {
	if !ok {
		return "—"
	}
	return esc(format(v))
}

// drawWorkingTime returns the figures of the dossier, by schema marker name,
// for the given year.
func drawWorkingTime(w workingTimeValues, year int) map[string]template.HTML {
	hours := func(v float64) string { return Count(int(v + 0.5)) }
	one := func(v float64) string { return Decimal(v, 1) }
	pct := func(v float64) string { return Decimal(v, 1) + " %" }
	out := map[string]template.HTML{}

	out["temps-travail-decomposition"] = template.HTML(figure{
		Title: fmt.Sprintf("Heures, emploi et productivité en %d", year),
		Note:  "Heures par habitant = heures par personne en emploi × part de la population en emploi. Ces heures sont des rapports entre totaux : elles ne décrivent l'année de travail de personne.",
		Body: workingTimeTable(
			[]string{"Heures par personne en emploi", "Population en emploi", "Heures par habitant", "Productivité horaire (UE = 100)", "PIB par habitant (UE = 100)"},
			func(geo string) []string {
				h, ok1 := w.ratio("hours_worked_thousand", "persons_employed_thousand", geo, year, 1)
				e, ok2 := w.ratio("persons_employed_thousand", "population_thousand", geo, year, 100)
				p, ok3 := w.ratio("hours_worked_thousand", "population_thousand", geo, year, 1)
				q, ok4 := w.get("productivity_hour_pps", geo, year)
				g, ok5 := w.get("gdp_head_pps", geo, year)
				return []string{cell(h, ok1, hours), cell(e, ok2, pct), cell(p, ok3, hours), cell(q, ok4, one), cell(g, ok5, one)}
			}),
		Source: "Eurostat, comptes nationaux (nama_10_a10_e, nama_10_pe, nama_10_lp_ulc, nama_10_pc) ; productivité et PIB en parités de pouvoir d'achat",
	}.html())

	out["temps-travail-hebdo"] = template.HTML(figure{
		Title: fmt.Sprintf("Durées hebdomadaires déclarées en %d, en heures", year),
		Note:  "Salariés de 15 à 64 ans, temps complet et temps partiel séparés. La durée habituelle est celle d'une semaine ordinaire ; la durée effective, celle de la semaine enquêtée.",
		Body: workingTimeTable(
			[]string{"Temps complet, habituelle", "Temps complet, effective", "Temps partiel, habituelle", "Non-salariés, habituelle", "Part du temps partiel"},
			func(geo string) []string {
				var r []string
				for _, s := range []string{"weekly_hours_usual_full_time", "weekly_hours_actual_full_time",
					"weekly_hours_usual_part_time", "weekly_hours_usual_self_employed"} {
					v, ok := w.get(s, geo, year)
					r = append(r, cell(v, ok, one))
				}
				v, ok := w.get("part_time_share", geo, year)
				return append(r, cell(v, ok, pct))
			}),
		Source: "Eurostat, enquête sur les forces de travail (lfsa_ewhun2, lfsa_ewhan2, lfsa_eppga)",
	}.html())

	// Evolutions, France, Germany and the Union.
	lineCountries := []struct{ code, name string }{{"FR", "France"}, {"DE", "Allemagne"}, {"EU27_2020", "Union européenne"}}
	var perPerson, productivity []chartSeries
	for _, c := range lineCountries {
		h := map[int]float64{}
		p := map[int]float64{}
		base, hasBase := w.get("productivity_hour_real_index", c.code, 2000)
		for y := 2000; y <= year; y++ {
			if v, ok := w.ratio("hours_worked_thousand", "persons_employed_thousand", c.code, y, 1); ok {
				h[y] = v
			}
			if v, ok := w.get("productivity_hour_real_index", c.code, y); ok && hasBase && base != 0 {
				p[y] = 100 * v / base
			}
		}
		perPerson = append(perPerson, chartSeries{c.name, h})
		productivity = append(productivity, chartSeries{c.name, p})
	}
	legend := []string{"France", "Allemagne", "Union européenne"}
	evolution := func(title, note string, series []chartSeries, format func(float64) string) string {
		return figure{
			Title: title, Note: note, Legend: legend,
			Body:   lines(yearsOf(series, 2000), series, false, format, format),
			Source: "Eurostat, comptes nationaux",
		}.html()
	}
	out["temps-travail-heures"] = template.HTML(evolution("Heures travaillées par an et par personne en emploi",
		"Temps complets, temps partiels et indépendants confondus. L'axe ne part pas de zéro.", perPerson, hours))
	out["temps-travail-productivite"] = template.HTML(evolution("Productivité réelle par heure travaillée, 2000 = 100",
		"En volume : les effets de prix sont retirés. L'axe ne part pas de zéro.", productivity,
		func(v float64) string { return Count(int(v + 0.5)) }))

	var pairs []pairRow
	for _, c := range workingTimeOECD {
		a, ok1 := w.get("oecd_annual_hours", c.code, 2000)
		b, ok2 := w.get("oecd_annual_hours", c.code, year)
		if ok1 && ok2 {
			pairs = append(pairs, pairRow{c.name, a, b})
		}
	}
	slices.SortStableFunc(pairs, func(a, b pairRow) int { return cmp.Compare(a.Then, b.Then) })
	out["temps-travail-ocde"] = template.HTML(figure{
		Title:  fmt.Sprintf("Durée annuelle par personne en emploi, 2000 et %d", year),
		Note:   "Point évidé : 2000 ; point plein : " + fmt.Sprint(year) + ". Comparer les évolutions plutôt que les niveaux.",
		Body:   dumbbells(pairs, hours, hours),
		Source: "OCDE, Average annual hours actually worked per worker",
	}.html())
	return out
}

func loadWorkingTime(ctx context.Context, pool *pgxpool.Pool) (map[string]template.HTML, error) {
	rows, err := pool.Query(ctx, `SELECT series, geo_code, year, value::float8 FROM core.working_time`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	w := workingTimeValues{}
	last := 0
	for rows.Next() {
		var series, geo string
		var year int
		var v float64
		if err := rows.Scan(&series, &geo, &year, &v); err != nil {
			return nil, err
		}
		if w[series] == nil {
			w[series] = map[string]map[int]float64{}
		}
		if w[series][geo] == nil {
			w[series][geo] = map[int]float64{}
		}
		w[series][geo][year] = v
		// The year shown is the last one with national accounts for France.
		if series == "hours_worked_thousand" && geo == "FR" {
			last = max(last, year)
		}
	}
	if err := rows.Err(); err != nil || last == 0 {
		return nil, err
	}
	return drawWorkingTime(w, last), nil
}
