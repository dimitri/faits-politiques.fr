package sitegen

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// La largeur d'un ruban doit être proportionnelle à son montant, la même pour
// tous les panneaux : c'est ce que le dessin promet.
func TestVatPanelRibbonsAreProportional(t *testing.T) {
	flows := []vatFlow{{"État", "s1", 100}, {"Sécurité sociale", "s2", 50}, {"Collectivités", "s3", 25}}
	svg := vatPanel("2000", flows, 400)
	// Chaque barre de destinataire : x = flowNodeX, hauteur en dernière valeur.
	re := regexp.MustCompile(`<rect class="barre (s[123])" x="[0-9.]+" y="[0-9.]+" width="[0-9]+" height="([0-9.]+)"/>`)
	heights := map[string]float64{}
	for _, m := range re.FindAllStringSubmatch(svg, -1) {
		h, err := strconv.ParseFloat(m[2], 64)
		if err != nil {
			t.Fatal(err)
		}
		heights[m[1]] = h
	}
	for i, class := range []string{"s1", "s2", "s3"} {
		if want := flows[i].Value * flowScale; math.Abs(heights[class]-want) > 0.06 {
			t.Errorf("barre %s : hauteur %.2f, attendue %.2f", class, heights[class], want)
		}
	}
	if strings.Count(svg, `class="ruban `) != 3 {
		t.Errorf("trois rubans attendus : %s", svg)
	}
}

// Un bénéficiaire sans montant n'a ni ruban ni barre, mais reste nommé.
func TestVatPanelKeepsEmptyRecipientLabelled(t *testing.T) {
	svg := vatPanel("2017", []vatFlow{{"État", "s1", 150}, {"Collectivités", "s3", 0}}, 300)
	if strings.Count(svg, `class="ruban `) != 1 {
		t.Errorf("un seul ruban attendu : %s", svg)
	}
	if !strings.Contains(svg, "Collectivités") {
		t.Error("le bénéficiaire sans montant doit rester nommé")
	}
}

func TestChangeText(t *testing.T) {
	for _, c := range []struct {
		then, now float64
		how       int
		want      string
	}{
		{46.5, 44.2, byPoints, "−2,3 points"},
		{98.8, 115.7, byPoints, "+16,9 points"},
		{1.0, 2.0, byPoints, "+1,0 point"},
		{10, 10.02, byPoints, "stable"},
		{100, 130, byRatio, "+30 % (euros courants)"},
		{100, 65, byRatio, "−35 % (euros courants)"},
	} {
		if got := changeText(c.then, c.now, c.how, billionsOne); got != c.want {
			t.Errorf("changeText(%v, %v) = %q, attendu %q", c.then, c.now, got, c.want)
		}
	}
	if got := changeText(0, 52800, byRatio, billions); got != "+52,8 Md€" {
		t.Errorf("départ nul : %q", got)
	}
}
