package sitegen

import (
	"math"
	"strings"
	"testing"
)

// Le barème par tranches : chaque taux ne frappe que sa tranche.
func TestIncomeTax(t *testing.T) {
	for _, c := range []struct{ income, want float64 }{
		{11600, 0},
		{29579, 0.11 * (29579 - 11600)},
		{40000, 0.11*(29579-11600) + 0.30*(40000-29579)},
		{200000, 0.11*(29579-11600) + 0.30*(84577-29579) + 0.41*(181917-84577) + 0.45*(200000-181917)},
	} {
		if got := incomeTax(c.income); math.Abs(got-c.want) > 0.01 {
			t.Errorf("revenu %.0f : impôt %.2f, attendu %.2f", c.income, got, c.want)
		}
	}
}

// Les graphiques n'écrivent rien sans données, et jamais de valeur non finie.
func TestCharts(t *testing.T) {
	s := []chartSeries{
		{Label: "A", Values: map[int]float64{2017: 10, 2018: 12, 2019: 8}},
		{Label: "B", Values: map[int]float64{2017: 0, 2018: 3, 2019: 4, 2020: 5}},
	}
	years := yearsOf(s, 2017)
	if len(years) != 3 {
		t.Fatalf("années communes %v", years)
	}
	for name, out := range map[string]string{
		"empilé":  stackedBars(years, s, billionsOne, plainTick),
		"signé":   signedBars(years, chartSeries{Label: "solde", Values: map[int]float64{2017: -3.4, 2018: -2.3, 2019: -2.4}}, percentOne, percentTick),
		"courbes": lines(years, s, false, percentOne, percentTick),
		"paliers": lines(years, s[:1], true, percentOne, percentTick),
		"paires":  dumbbells([]pairRow{{"A", 40, 44}, {"B", 46, 41}}, oneDecimal, percentTick),
		"cascade": waterfall([]step{{Label: "a", Value: 2.3}, {Label: "b", Value: -2}, {Label: "c", Value: 0.3, Total: true}}, signedPoints, plainTick),
		"barème":  incomeScaleDiagram(),
	} {
		if !strings.Contains(out, "<svg") || strings.Contains(out, "NaN") || strings.Contains(out, "Inf") {
			t.Errorf("%s : dessin invalide", name)
		}
	}
	if stackedBars(nil, s, billionsOne, plainTick) != "" || lines([]int{2017}, s, false, percentOne, percentTick) != "" {
		t.Error("moins de deux années : pas de dessin")
	}
	if (figure{Title: "vide"}).html() != "" {
		t.Error("une figure sans dessin ne s'écrit pas")
	}
}
