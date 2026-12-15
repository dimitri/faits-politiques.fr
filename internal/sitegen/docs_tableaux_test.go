package sitegen

import (
	"strings"
	"testing"
)

func TestMarkShortCells(t *testing.T) {
	in := `<table><tr><th>Poste</th><th style="text-align:right">2017</th></tr>` +
		`<tr><td>Une phrase assez longue pour devoir passer à la ligne dans une cellule</td>` +
		`<td style="text-align:right">151,1 Md€</td><td>2018</td><td>−2,3 points</td><td>loi de 2018</td>` +
		`<td style="text-align:right"><em>20,1</em></td><td>341596294, 938904851, 938899077</td><td>9 740 000 €</td></tr></table>`
	out := markShortCells(in)
	for _, want := range []string{
		`<th class="nw" style="text-align:right">2017</th>`,
		"<td class=\"nw\" style=\"text-align:right\">151,1\u00a0Md€</td>",
		`<td class="nw">2018</td>`,
		`<td class="nw">−2,3 points</td>`,
		"<td class=\"nw\">9\u00a0740\u00a0000\u00a0€</td>",
		`<td class="nw" style="text-align:right"><em>20,1</em></td>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("manque %s dans %s", want, out)
		}
	}
	for _, not := range []string{
		`<td class="nw">Une phrase`, `<th class="nw">Poste`, `<td class="nw">loi de 2018`, `<td class="nw">341596294`,
	} {
		if strings.Contains(out, not) {
			t.Errorf("ne devait pas être marqué : %s", not)
		}
	}
}

func TestGlueNumbersInSentences(t *testing.T) {
	got := glueNumbers(`4 029,9 M€ / −5 182,6 M€ selon l'annuaire, 12 %`)
	want := "4\u00a0029,9\u00a0M€ / −5\u00a0182,6\u00a0M€ selon l'annuaire, 12\u00a0%"
	if got != want {
		t.Errorf("%q", got)
	}
}
