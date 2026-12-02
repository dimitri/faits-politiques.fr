package sitegen

// Graphiques des dossiers : peu de formes, une seule échelle par dessin, des
// barres qui partent de zéro, la couleur réservée à l'identité d'une série
// (--s1, --s2, --s3, dans cet ordre), le texte à l'encre. Chaque graphique
// porte sa définition, sa source et le tableau de ses valeurs.

import (
	"fmt"
	"html/template"
	"math"
	"slices"
	"strings"
)

type chartSeries struct {
	Label  string
	Values map[int]float64
}

// figure habille un dessin : titre, ce qui est mesuré, légende, source et
// valeurs en tableau.
type figure struct {
	Title, Note, Source string
	Body                string
	Legend              []string // une entrée par série, dans l'ordre des couleurs
	Table               string
}

func (f figure) html() string {
	if f.Body == "" {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<figure class="graphique"><figcaption><b>%s</b>`, esc(f.Title))
	if f.Note != "" {
		fmt.Fprintf(&b, `<span>%s</span>`, esc(f.Note))
	}
	b.WriteString(`</figcaption>`)
	if len(f.Legend) > 1 {
		b.WriteString(`<p class="series">`)
		for i, l := range f.Legend {
			fmt.Fprintf(&b, `<span><i class="s%d"></i>%s</span>`, i+1, esc(l))
		}
		b.WriteString(`</p>`)
	}
	b.WriteString(f.Body)
	if f.Source != "" {
		fmt.Fprintf(&b, `<p class="source">%s</p>`, esc(f.Source))
	}
	if f.Table != "" {
		fmt.Fprintf(&b, `<details><summary>Les valeurs</summary><div class="scroll">%s</div></details>`, f.Table)
	}
	b.WriteString(`</figure>`)
	return b.String()
}

func esc(s string) string { return template.HTMLEscapeString(s) }

// yearsOf rend, triées, les années pour lesquelles toutes les séries ont une
// valeur.
func yearsOf(series []chartSeries, from int) []int {
	if len(series) == 0 {
		return nil
	}
	var years []int
	for y := range series[0].Values {
		if y < from {
			continue
		}
		ok := true
		for _, s := range series[1:] {
			if _, has := s.Values[y]; !has {
				ok = false
			}
		}
		if ok {
			years = append(years, y)
		}
	}
	slices.Sort(years)
	return years
}

func yearTable(years []int, series []chartSeries, format func(float64) string) string {
	var b strings.Builder
	b.WriteString(`<table><thead><tr><th>Année</th>`)
	for _, s := range series {
		fmt.Fprintf(&b, `<th class="r">%s</th>`, esc(s.Label))
	}
	b.WriteString(`</tr></thead><tbody>`)
	for _, y := range years {
		fmt.Fprintf(&b, `<tr><td>%d</td>`, y)
		for _, s := range series {
			fmt.Fprintf(&b, `<td class="r">%s</td>`, esc(format(s.Values[y])))
		}
		b.WriteString(`</tr>`)
	}
	b.WriteString(`</tbody></table>`)
	return b.String()
}

// niceStep : un pas de graduation rond, pour au plus quatre intervalles.
func niceStep(span float64) float64 {
	if span <= 0 {
		return 1
	}
	raw := span / 4
	mag := math.Pow(10, math.Floor(math.Log10(raw)))
	for _, m := range []float64{1, 2, 2.5, 5, 10} {
		if m*mag >= raw {
			return m * mag
		}
	}
	return 10 * mag
}

const (
	chartW, chartH          = 640.0, 270.0
	marginL, marginR        = 44.0, 12.0
	marginT, marginB        = 22.0, 26.0
	plotW, plotH            = chartW - marginL - marginR, chartH - marginT - marginB
	segmentGap, endRounding = 2.0, 4.0
)

func openSVG(b *strings.Builder, h float64, aria string) {
	fmt.Fprintf(b, `<div class="toile"><svg viewBox="0 0 %.0f %.0f" role="img" aria-label="%s">`,
		chartW, h, esc(aria))
}

// openSchema : un schéma à étiquettes placées à la main ; sur un écran étroit
// il défile au lieu de rapetisser.
func openSchema(b *strings.Builder, h float64, aria string) {
	fmt.Fprintf(b, `<div class="toile"><svg class="plan" viewBox="0 0 %.0f %.0f" role="img" aria-label="%s">`,
		chartW, h, esc(aria))
}

func closeSVG(b *strings.Builder) { b.WriteString(`</svg></div>`) }

// grid trace les graduations horizontales entre lo et hi.
func grid(b *strings.Builder, lo, hi, step float64, y func(float64) float64, tick func(float64) string) {
	for v := lo; v <= hi+step/1000; v += step {
		cl := "grille"
		if math.Abs(v) < step/1000 {
			cl = "base"
		}
		fmt.Fprintf(b, `<line class="%s" x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f"/>`,
			cl, marginL, y(v), chartW-marginR, y(v))
		fmt.Fprintf(b, `<text class="grad" x="%.1f" y="%.1f">%s</text>`, marginL-6, y(v)+4, esc(tick(v)))
	}
}

func yearLabel(b *strings.Builder, i, n, year int, x, y float64) {
	every := 1
	if n > 14 {
		every = 3
	} else if n > 10 {
		every = 2
	}
	// La dernière année est toujours nommée, ses voisines trop proches non.
	if i == n-1 || (i%every == 0 && n-1-i >= every) {
		fmt.Fprintf(b, `<text class="an" x="%.1f" y="%.1f">%d</text>`, x, y, year)
	}
}

// endLabel écrit la valeur de la première ou de la dernière barre, calée sur le
// bord de la barre tourné vers l'extérieur : centrée, elle mordrait sur les
// graduations ou sortirait du dessin quand les barres sont étroites.
func endLabel(b *strings.Builder, first bool, x, w, y float64, text string) {
	class, at := "val deb", x
	if !first {
		class, at = "val fin", x+w
	}
	fmt.Fprintf(b, `<text class="%s" x="%.1f" y="%.1f">%s</text>`, class, at, y, esc(text))
}

// bar dessine une barre posée sur y0 et finissant en y1, arrondie à son
// extrémité de données quand rounded est vrai.
func bar(b *strings.Builder, class string, x, w, y0, y1 float64, rounded bool, title string) {
	h := math.Abs(y0 - y1)
	if h <= 0.3 {
		return
	}
	r := 0.0
	if rounded {
		r = min(endRounding, h, w/2)
	}
	dir := 1.0 // vers le haut
	if y1 > y0 {
		dir = -1
	}
	fmt.Fprintf(b, `<path class="%s" d="M%.1f %.1fV%.1fQ%.1f %.1f %.1f %.1fH%.1fQ%.1f %.1f %.1f %.1fV%.1fZ"><title>%s</title></path>`,
		class, x, y0, y1+dir*r, x, y1, x+r, y1, x+w-r, x+w, y1, x+w, y1+dir*r, y0, esc(title))
}

// stackedBars : un total par année, partagé entre des séries toujours dans le
// même ordre. Le total est écrit sur la première et la dernière barre.
func stackedBars(years []int, series []chartSeries, format, tick func(float64) string) string {
	if len(years) < 2 {
		return ""
	}
	totals := map[int]float64{}
	var top float64
	for _, y := range years {
		for _, s := range series {
			totals[y] += s.Values[y]
		}
		top = max(top, totals[y])
	}
	if top <= 0 {
		return ""
	}
	step := niceStep(top)
	hi := math.Ceil(top/step) * step
	y := func(v float64) float64 { return marginT + plotH*(1-v/hi) }
	var b strings.Builder
	openSVG(&b, chartH, fmt.Sprintf("De %d à %d : %s puis %s", years[0], years[len(years)-1],
		format(totals[years[0]]), format(totals[years[len(years)-1]])))
	grid(&b, 0, hi, step, y, tick)
	slot := plotW / float64(len(years))
	w := min(slot*0.68, 34)
	for i, year := range years {
		x := marginL + slot*float64(i) + (slot-w)/2
		last := -1
		for k, s := range series {
			if s.Values[year] > 0 {
				last = k
			}
		}
		cumul := 0.0
		for k, s := range series {
			v := s.Values[year]
			if v <= 0 {
				continue
			}
			bottom := y(cumul)
			if cumul > 0 {
				bottom -= segmentGap
			}
			cumul += v
			bar(&b, fmt.Sprintf("s%d", k+1), x, w, bottom, y(cumul), k == last,
				fmt.Sprintf("%d — %s : %s", year, s.Label, format(v)))
		}
		if i == 0 || i == len(years)-1 {
			endLabel(&b, i == 0, x, w, y(totals[year])-6, format(totals[year]))
		}
		yearLabel(&b, i, len(years), year, x+w/2, chartH-8)
	}
	closeSVG(&b)
	return b.String()
}

// signedBars : une seule série, barres vers le haut ou vers le bas depuis zéro.
func signedBars(years []int, s chartSeries, format, tick func(float64) string) string {
	if len(years) < 2 {
		return ""
	}
	var lo, hi float64
	for _, y := range years {
		lo, hi = min(lo, s.Values[y]), max(hi, s.Values[y])
	}
	step := niceStep(hi - lo)
	lo, hi = math.Floor(lo/step)*step, math.Ceil(hi/step)*step
	if hi == lo {
		return ""
	}
	y := func(v float64) float64 { return marginT + plotH*(hi-v)/(hi-lo) }
	var b strings.Builder
	openSVG(&b, chartH, fmt.Sprintf("%s, de %d à %d", s.Label, years[0], years[len(years)-1]))
	grid(&b, lo, hi, step, y, tick)
	slot := plotW / float64(len(years))
	w := min(slot*0.68, 34)
	for i, year := range years {
		v := s.Values[year]
		x := marginL + slot*float64(i) + (slot-w)/2
		bar(&b, "s1", x, w, y(0), y(v), true, fmt.Sprintf("%d : %s", year, format(v)))
		if i == 0 || i == len(years)-1 {
			at := y(v) - 6
			if v < 0 {
				at = y(v) + 15
			}
			endLabel(&b, i == 0, x, w, at, format(v))
		}
		// L'axe des années reste en bas, même quand les barres descendent.
		yearLabel(&b, i, len(years), year, x+w/2, chartH-4)
	}
	closeSVG(&b)
	return b.String()
}

// lines : au plus trois séries de même unité sur une échelle commune, qui ne
// part pas forcément de zéro (la légende de la figure le dit). stairs trace des
// paliers au lieu de segments obliques.
func lines(years []int, series []chartSeries, stairs bool, format, tick func(float64) string) string {
	if len(years) < 2 || len(series) == 0 {
		return ""
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, s := range series {
		for _, y := range years {
			lo, hi = min(lo, s.Values[y]), max(hi, s.Values[y])
		}
	}
	step := niceStep(max(hi-lo, hi*0.05))
	lo, hi = math.Floor(lo/step)*step, math.Ceil(hi/step)*step
	if lo > 0 {
		lo -= step
	}
	y := func(v float64) float64 { return marginT + plotH*(hi-v)/(hi-lo) }
	slot := plotW / float64(len(years))
	x := func(i int) float64 { return marginL + slot*(float64(i)+0.5) }
	var b strings.Builder
	openSVG(&b, chartH, fmt.Sprintf("De %d à %d", years[0], years[len(years)-1]))
	grid(&b, lo, hi, step, y, tick)
	n := len(years)
	for k, s := range series {
		var d strings.Builder
		for i, year := range years {
			v := s.Values[year]
			switch {
			case stairs && i == 0:
				fmt.Fprintf(&d, "M%.1f %.1fH%.1f", x(i)-slot/2, y(v), x(i)+slot/2)
			case stairs:
				fmt.Fprintf(&d, "V%.1fH%.1f", y(v), x(i)+slot/2)
			case i == 0:
				fmt.Fprintf(&d, "M%.1f %.1f", x(i), y(v))
			default:
				fmt.Fprintf(&d, "L%.1f %.1f", x(i), y(v))
			}
		}
		fmt.Fprintf(&b, `<path class="trait s%d" d="%s"/>`, k+1, d.String())
		for i, year := range years {
			v := s.Values[year]
			if !stairs {
				fmt.Fprintf(&b, `<circle class="pt s%d" cx="%.1f" cy="%.1f" r="4"/>`, k+1, x(i), y(v))
			}
			// Cible de survol plus large que la marque.
			fmt.Fprintf(&b, `<circle class="cible" cx="%.1f" cy="%.1f" r="12"><title>%d — %s : %s</title></circle>`,
				x(i), y(v), year, esc(s.Label), esc(format(v)))
		}
	}
	// Étiquettes aux deux bouts : au-dessus pour la série la plus haute,
	// au-dessous pour les autres, ce qui évite qu'elles se chevauchent.
	for _, i := range []int{0, n - 1} {
		for k, s := range series {
			v := s.Values[years[i]]
			at := y(v) - 9
			for j, other := range series {
				if j != k && other.Values[years[i]] > v {
					at = y(v) + 18
				}
			}
			fmt.Fprintf(&b, `<text class="val" x="%.1f" y="%.1f">%s</text>`, x(i), at, esc(format(v)))
		}
	}
	for i, year := range years {
		yearLabel(&b, i, n, year, x(i), chartH-8)
	}
	closeSVG(&b)
	return b.String()
}

type pairRow struct {
	Label        string
	Before, Then float64
}

// dumbbells : pour chaque ligne, la valeur de départ (point évidé) et la valeur
// d'arrivée (point plein), reliées. Les lignes gardent l'ordre reçu.
func dumbbells(rows []pairRow, format, tick func(float64) string) string {
	if len(rows) == 0 {
		return ""
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, r := range rows {
		lo, hi = min(lo, r.Before, r.Then), max(hi, r.Before, r.Then)
	}
	step := niceStep(hi - lo)
	lo, hi = math.Floor((lo-step/2)/step)*step, math.Ceil((hi+step/2)/step)*step
	const left, rowH, top = 170.0, 30.0, 10.0
	h := top + rowH*float64(len(rows)) + 26
	x := func(v float64) float64 { return left + (chartW-left-30)*(v-lo)/(hi-lo) }
	var b strings.Builder
	openSVG(&b, h, "Comparaison de deux années, ligne par ligne")
	for v := lo; v <= hi+step/1000; v += step {
		fmt.Fprintf(&b, `<line class="grille" x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f"/>`, x(v), top, x(v), h-24)
		fmt.Fprintf(&b, `<text class="an" x="%.1f" y="%.1f">%s</text>`, x(v), h-8, esc(tick(v)))
	}
	for i, r := range rows {
		cy := top + rowH*(float64(i)+0.5)
		fmt.Fprintf(&b, `<text class="ligne" x="0" y="%.1f">%s</text>`, cy+4, esc(r.Label))
		fmt.Fprintf(&b, `<line class="lien" x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f"/>`, x(r.Before), cy, x(r.Then), cy)
		fmt.Fprintf(&b, `<circle class="depart" cx="%.1f" cy="%.1f" r="5"><title>%s, départ : %s</title></circle>`,
			x(r.Before), cy, esc(r.Label), esc(format(r.Before)))
		fmt.Fprintf(&b, `<circle class="pt s1" cx="%.1f" cy="%.1f" r="5"><title>%s, arrivée : %s</title></circle>`,
			x(r.Then), cy, esc(r.Label), esc(format(r.Then)))
		// Chaque valeur à l'extérieur de la paire, du côté de son point.
		lowAnchor, highAnchor := "val fin", "val deb"
		low, high := r.Before, r.Then
		if low > high {
			low, high = high, low
		}
		fmt.Fprintf(&b, `<text class="%s" x="%.1f" y="%.1f">%s</text>`, lowAnchor, x(low)-9, cy+4, esc(format(low)))
		fmt.Fprintf(&b, `<text class="%s" x="%.1f" y="%.1f">%s</text>`, highAnchor, x(high)+9, cy+4, esc(format(high)))
	}
	closeSVG(&b)
	return b.String()
}

type step struct {
	Label string
	Value float64
	Total bool // une somme, posée sur zéro, et non un apport
}

// waterfall : des apports qui s'enchaînent depuis zéro, puis leur somme.
func waterfall(steps []step, format, tick func(float64) string) string {
	if len(steps) < 2 {
		return ""
	}
	var lo, hi, run float64
	for _, s := range steps {
		if !s.Total {
			run += s.Value
		} else {
			run = s.Value
		}
		lo, hi = min(lo, run), max(hi, run)
	}
	gr := niceStep(hi - lo)
	lo, hi = math.Floor(lo/gr)*gr, math.Ceil(hi/gr+0.2)*gr
	y := func(v float64) float64 { return marginT + (plotH-14)*(hi-v)/(hi-lo) }
	var b strings.Builder
	openSVG(&b, chartH, "Décomposition d'une variation")
	grid(&b, lo, hi, gr, y, tick)
	slot := plotW / float64(len(steps))
	run = 0
	for i, s := range steps {
		x := marginL + slot*float64(i) + slot/2 - 28
		from, to, class := run, run+s.Value, "s1"
		if s.Total {
			from, to, class = 0, s.Value, "s3"
		} else if s.Value < 0 {
			class = "s2"
		}
		bar(&b, class, x, 56, y(from), y(to), true, s.Label+" : "+format(s.Value))
		at := min(y(from), y(to)) - 6
		fmt.Fprintf(&b, `<text class="val" x="%.1f" y="%.1f">%s</text>`, x+28, at, esc(format(s.Value)))
		fmt.Fprintf(&b, `<text class="an" x="%.1f" y="%.1f">%s</text>`, x+28, chartH-8, esc(s.Label))
		run = to
	}
	closeSVG(&b)
	return b.String()
}
