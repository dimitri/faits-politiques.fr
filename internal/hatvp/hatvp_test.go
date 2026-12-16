package hatvp

import (
	"encoding/xml"
	"strings"
	"testing"
)

func decodeBlock(t *testing.T, block, inner string) []item {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader("<" + block + ">" + inner + "</" + block + ">"))
	if _, err := dec.Token(); err != nil {
		t.Fatal(err)
	}
	items, err := readBlock(dec, block)
	if err != nil {
		t.Fatal(err)
	}
	return items
}

// Les dates viennent après les montants dans le XML : elles doivent valoir
// pour toutes les années de l'élément, et pour lui seul.
func TestReadBlockGroupeParElement(t *testing.T) {
	got := decodeBlock(t, "participationDirigeantDto", `<items>
	  <items><nomSociete>Alpha</nomSociete><activite>Administrateur</activite>
	    <remuneration><brutNet>Net</brutNet><montant>
	      <montant><annee>2023</annee><montant>1 200</montant></montant>
	      <montant><annee>2024</annee><montant>0</montant></montant></montant></remuneration>
	    <dateDebut>01/2023</dateDebut><dateFin>12/2024</dateFin></items>
	  <items><nomSociete>Beta</nomSociete><activite>Président</activite><dateDebut>03/2025</dateDebut></items>
	</items>`)
	if len(got) != 4 {
		t.Fatalf("4 lignes attendues, %d lues : %+v", len(got), got)
	}
	for _, it := range got[:3] {
		if it.Element != 0 || it.Employer != "Alpha" || it.Description != "Administrateur" || it.Start != "01/2023" || it.End != "12/2024" {
			t.Errorf("premier élément mal lu : %+v", it)
		}
	}
	if b := got[3]; b.Element != 1 || b.Employer != "Beta" || b.Start != "03/2025" || b.End != "" {
		t.Errorf("second élément mal lu : %+v", b)
	}
}

func TestReadBlockParticipationFinanciere(t *testing.T) {
	got := decodeBlock(t, "participationFinanciereDto", `<items><items>
	  <nomSociete>SCI [Données non publiées]</nomSociete><evaluation>130000</evaluation>
	  <remuneration>0€</remuneration><capitalDetenu>11</capitalDetenu><nombreParts>130000</nombreParts>
	</items></items>`)
	if len(got) != 1 {
		t.Fatalf("1 ligne attendue, %d lues", len(got))
	}
	it := got[0]
	if it.Employer != "SCI [Données non publiées]" || it.Valuation != "130000" || it.Capital != "11" || it.Shares != "130000" {
		t.Errorf("participation mal lue : %+v", it)
	}
}
