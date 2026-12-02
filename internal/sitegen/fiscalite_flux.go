package sitegen

// La TVA partagée entre les trois budgets, dessinée en rubans dont la largeur
// est proportionnelle au montant, pour deux années côte à côte, à la même
// échelle : un ruban deux fois plus épais porte deux fois plus de TVA.

import (
	"fmt"
	"strings"
)

type vatFlow struct {
	Name  string
	Class string // s1, s2, s3 : la couleur de l'ensemble ; s0 : sans couleur propre
	Value float64
}

// Le projet de loi de finances pour 2027 (non adopté), en comptabilité
// budgétaire, en milliards d'euros : docs/fiscalite-tva-2017-2027-donnees.md,
// tableau 6. L'État et la Sécurité sociale viennent du Sénat et de l'article
// 49 du projet ; les collectivités, somme des trois montants du rapport sur
// les finances publiques locales annexé au projet.
var vat2027 = []vatFlow{
	{"État", "s1", 107.0},
	{"Sécurité sociale", "s2", 56.8},
	{"Collectivités", "s3", 53.3},
	{"Audiovisuel public", "s0", 3.8},
}

const (
	flowW         = 380.0 // largeur d'un panneau
	flowScale     = 1.2   // pixels par milliard d'euros, la même pour tous les panneaux
	flowTop       = 34.0
	flowSourceX   = 0.0
	flowBarW      = 18.0
	flowNodeX     = 226.0
	flowLabelX    = flowNodeX + flowBarW + 8
	flowSlotMin   = 40.0
	flowSlotSpace = 10.0
)

func totalOf(flows []vatFlow) float64 {
	var t float64
	for _, f := range flows {
		t += f.Value
	}
	return t
}

// flowHeight : la hauteur dont un panneau a besoin.
func flowHeight(flows []vatFlow) float64 {
	h := flowTop
	for _, f := range flows {
		h += max(f.Value*flowScale, flowSlotMin) + flowSlotSpace
	}
	return h
}

// vatPanel dessine un panneau : la TVA reçue à gauche, ses bénéficiaires à
// droite, un ruban de chacun à l'autre.
func vatPanel(year string, flows []vatFlow, height float64) string {
	total := totalOf(flows)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="panneau-svg" viewBox="0 0 %.0f %.0f" role="img" aria-label="%s">`,
		flowW, height, esc("La TVA reçue en "+year+" : "+vatSummary(flows)))
	fmt.Fprintf(&b, `<text class="etq-nom" x="%.0f" y="16">TVA reçue</text><text class="etq-val" x="%.0f" y="31">%s</text>`,
		flowSourceX, flowSourceX, esc(billionsOne(total)))
	fmt.Fprintf(&b, `<rect class="barre s9" x="%.0f" y="%.1f" width="%.0f" height="%.1f"/>`,
		flowSourceX, flowTop, flowBarW, total*flowScale)
	srcY, slotY := flowTop, flowTop
	for _, f := range flows {
		h := f.Value * flowScale
		slot := max(h, flowSlotMin)
		nodeY := slotY + (slot-h)/2
		if f.Value > 0 {
			x1, x2 := flowSourceX+flowBarW, flowNodeX
			mid := (x1 + x2) / 2
			fmt.Fprintf(&b, `<path class="ruban %s" d="M%.1f %.1fC%.1f %.1f %.1f %.1f %.1f %.1fL%.1f %.1fC%.1f %.1f %.1f %.1f %.1f %.1fZ">`+
				`<title>%s : %s, soit %s %% de la TVA reçue</title></path>`,
				f.Class, x1, srcY, mid, srcY, mid, nodeY, x2, nodeY,
				x2, nodeY+h, mid, nodeY+h, mid, srcY+h, x1, srcY+h,
				esc(f.Name), esc(billionsOne(f.Value)), Decimal(100*f.Value/total, 0))
			fmt.Fprintf(&b, `<rect class="barre %s" x="%.1f" y="%.1f" width="%.0f" height="%.1f"/>`,
				f.Class, flowNodeX, nodeY, flowBarW, h)
		}
		mid := slotY + slot/2
		fmt.Fprintf(&b, `<text class="etq-nom" x="%.1f" y="%.1f">%s</text>`, flowLabelX, mid-2, esc(f.Name))
		fmt.Fprintf(&b, `<text class="etq-val" x="%.1f" y="%.1f">%s · %s %%</text>`,
			flowLabelX, mid+15, esc(billionsOne(f.Value)), Decimal(100*f.Value/total, 0))
		srcY += h
		slotY += slot + flowSlotSpace
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func vatSummary(flows []vatFlow) string {
	var parts []string
	for _, f := range flows {
		parts = append(parts, f.Name+" "+billionsOne(f.Value))
	}
	return strings.Join(parts, ", ")
}

// vatFlowsDiagram : la TVA des trois budgets en 2017 et dans le projet pour
// 2027, côte à côte.
func (c *fiscalCharts) vatFlowsDiagram() string {
	state := c.tax("État", "D211", "S1311")
	social := c.tax("Sécurité sociale", "D211", "S1314")
	local := c.tax("Collectivités", "D211", "S1313")
	series := []chartSeries{state, social, local}
	years := yearsOf(series, studyStart)
	if len(years) == 0 || years[0] != studyStart {
		return ""
	}
	last := years[len(years)-1]
	at := func(year int) []vatFlow {
		return []vatFlow{
			{"État", "s1", state.Values[year]},
			{"Sécurité sociale", "s2", social.Values[year]},
			{"Collectivités", "s3", local.Values[year]},
		}
	}
	first := at(studyStart)
	height := max(flowHeight(first), flowHeight(vat2027)) + 4

	var b strings.Builder
	b.WriteString(`<div class="panneaux">`)
	fmt.Fprintf(&b, `<div class="panneau"><p class="panneau-titre"><b>%d</b><span>comptes nationaux</span></p>%s</div>`,
		studyStart, vatPanel(fmt.Sprint(studyStart), first, height))
	fmt.Fprintf(&b, `<div class="panneau"><p class="panneau-titre"><b>2027</b><span>projet de loi de finances, non adopté</span></p>%s</div>`,
		vatPanel("2027, selon le projet de loi de finances", vat2027, height))
	b.WriteString(`</div>`)

	var t strings.Builder
	fmt.Fprintf(&t, `<table><thead><tr><th>Md€</th><th class="r">%d</th><th class="r">%d</th><th class="r">2027 (projet)</th></tr></thead><tbody>`,
		studyStart, last)
	for i, f := range first {
		fmt.Fprintf(&t, `<tr><td>%s</td><td class="r">%s</td><td class="r">%s</td><td class="r">%s</td></tr>`,
			esc(f.Name), billionsOne(f.Value), billionsOne(at(last)[i].Value), billionsOne(vat2027[i].Value))
	}
	fmt.Fprintf(&t, `<tr><td>Audiovisuel public</td><td class="r">—</td><td class="r">—</td><td class="r">%s</td></tr>`,
		billionsOne(vat2027[3].Value))
	fmt.Fprintf(&t, `<tr><td><b>Total</b></td><td class="r">%s</td><td class="r">%s</td><td class="r">%s</td></tr></tbody></table>`,
		billionsOne(totalOf(first)), billionsOne(totalOf(at(last))), billionsOne(totalOf(vat2027)))

	return figure{
		Title: fmt.Sprintf("La TVA entre les trois budgets, en %d et dans le projet pour 2027", studyStart),
		Note: "La largeur de chaque ruban est proportionnelle au montant de TVA reçu ; les deux dessins ont la même échelle. " +
			"Le budget de l'État reçoit toujours la plus grande part, mais elle passe de 93 % à moins de la moitié.",
		Source: "2017 : Eurostat, comptes nationaux (taxes du type TVA, par sous-secteur). " +
			"2027 : projet de loi de finances, comptabilité budgétaire (Sénat ; article 49 du projet ; rapport sur les finances publiques locales). " +
			"Le projet n'est pas adopté ; la part des collectivités et le total sont des sommes calculées par le site. " +
			"Les deux sources n'ont pas la même méthode, mais en 2025 elles donnent des montants voisins (État 98,7 et 98,1 ; Sécurité sociale 57,4 et 57,0).",
		Body:  b.String(),
		Table: t.String(),
	}.html()
}
