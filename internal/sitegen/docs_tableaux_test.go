package sitegen

import (
	"strings"
	"testing"
)

func TestMarkShortCells(t *testing.T) {
	in := `<table><tr><th>Poste</th><th style="text-align:right">2017</th></tr>` +
		`<tr><td>Une phrase assez longue pour devoir passer à la ligne dans une cellule</td>` +
		`<td style="text-align:right">151,1 Md€</td><td>2018</td><td>−2,3 points</td><td>loi de 2018</td>` +
		`<td style="text-align:right"><em>20,1</em></td></tr></table>`
	out := markShortCells(in)
	for _, want := range []string{
		`<th class="n" style="text-align:right">2017</th>`,
		`<td class="n" style="text-align:right">151,1 Md€</td>`,
		`<td class="n">2018</td>`,
		`<td class="n">−2,3 points</td>`,
		`<td class="n" style="text-align:right"><em>20,1</em></td>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("manque %s dans %s", want, out)
		}
	}
	for _, not := range []string{
		`<td class="n">Une phrase`, `<th class="n">Poste`, `<td class="n">loi de 2018`,
	} {
		if strings.Contains(out, not) {
			t.Errorf("ne devait pas être marqué : %s", not)
		}
	}
}
