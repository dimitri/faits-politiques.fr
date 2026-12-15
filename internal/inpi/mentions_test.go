package inpi

import (
	"slices"
	"testing"
)

func TestSirens(t *testing.T) {
	texte := "Siren 378 901 946 RCS Nanterre, capital de 191 613 878,88 euros ; société 509750105 ; n° 123456789 ; 378901946 €"
	if got := sirens(texte); !slices.Equal(got, []string{"378901946", "509750105"}) {
		t.Fatalf("sirens = %v", got)
	}
}

func TestPersonnes(t *testing.T) {
	l := lexique{
		prenoms:  map[string]bool{"OLIVIER": true, "AGNES": true, "SYLVIA": true, "THIERRY": true, "LUC": true, "LORENZ": true},
		courants: map[string]bool{"DIRECTEUR": true, "QUALITE": true},
	}
	texte := "nomination d'Agnès Durand, Sylvia Lambert et Olivier Moreau en qualité d'administrateur ;\n" +
		"démission de M. Thierry LEROY et de M. Luc\nGIRARD ; Lorenz von Hohenau-Stein ; " +
		"Le Conseil d'Administration de Paris ; Mme Yasmine SEKKAT ; Luc Li LI ; M En ; Thierry Président-Directeur"
	got := l.personnes(texte)
	for _, cle := range []string{"AGNES DURAND", "SYLVIA LAMBERT", "OLIVIER MOREAU", "THIERRY LEROY", "LUC GIRARD",
		"LORENZ VON HOHENAU STEIN", "YASMINE SEKKAT"} {
		if _, ok := got[cle]; !ok {
			t.Errorf("%q manque : %v", cle, got)
		}
	}
	if len(got) != 7 {
		t.Errorf("%d noms au lieu de 7 : %v", len(got), got)
	}
}
