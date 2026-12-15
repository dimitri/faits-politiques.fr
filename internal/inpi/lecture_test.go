package inpi

import (
	"strings"
	"testing"
)

func TestReadRegistryKeepsOnlyWhatASheetNeeds(t *testing.T) {
	const in = `[{"siren":"123456789","formality":{"content":{"natureCreation":{"dateCreation":"2020-01-02"},
	"personneMorale":{"identite":{"entreprise":{"denomination":"EXEMPLE","formeJuridique":"5710"}},
	"composition":{"pouvoirs":[
	 {"roleEntreprise":"73","actif":true,"individu":{"descriptionPersonne":{"nom":"Lefèvre","nomUsage":"d'Œuvre",
	  "prenoms":["Jean-Noël","Paul"],"dateDeNaissance":"1970-03"}}},
	 {"roleEntreprise":"71","entreprise":{"siren":"987654321","denomination":"MERE"}}]}}}}}]`
	var got []Company
	if err := ReadRegistry(strings.NewReader(in), func(c Company) error { got = append(got, c); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || len(got[0].Offices) != 2 || got[0].Created != "2020-01-02" {
		t.Fatalf("lecture : %+v", got)
	}
	p := got[0].Offices[0].Person
	if p == nil || p.Name != "LEFEVRE" || p.UsageName != "D OEUVRE" || p.FirstName != "JEAN NOEL" || p.Month != "1970-03" {
		t.Errorf("personne : %+v", p)
	}
	if got[0].Offices[1].CompanySIREN != "987654321" || got[0].Offices[1].Person != nil {
		t.Errorf("dirigeant personne morale : %+v", got[0].Offices[1])
	}
}

func TestReadSearchSplitsBirthAndUsageNames(t *testing.T) {
	const in = `{"results":[{"siren":"123456789","nom_raison_sociale":"EXEMPLE","dirigeants":[
	 {"type_dirigeant":"personne physique","nom":"DUPONT (MARTIN)","prenoms":"ANNE MARIE","date_de_naissance":"1965-07","qualite":"Gérant"}]}]}`
	var got []Company
	if err := ReadSearch(strings.NewReader(in), func(c Company) error { got = append(got, c); return nil }); err != nil {
		t.Fatal(err)
	}
	p := got[0].Offices[0].Person
	if p.Name != "DUPONT" || p.UsageName != "MARTIN" || p.FirstName != "ANNE" || p.Label != "Anne Martin" {
		t.Errorf("personne : %+v", p)
	}
}
