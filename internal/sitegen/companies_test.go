package sitegen

import (
	"context"
	"strings"
	"testing"
)

func TestCompanySearch(t *testing.T) {
	sink := DirSink{Root: t.TempDir()}
	ctx := context.Background()
	if _, err := sink.Put(ctx, CompanyNamesKey, []byte(
		`[["111111111","SOCIÉTÉ GÉNÉRALE"],["222222222","LA GENERALE DE SANTE"],["333333333","DANONE"]]`)); err != nil {
		t.Fatal(err)
	}
	idx, err := LoadCompanyIndex(ctx, DirSource{Root: sink.Root})
	if err != nil {
		t.Fatal(err)
	}
	got, more := idx.Search("generale", "/fp", 10)
	if more || len(got) != 2 || got[0].URL != "/fp/societe/222222222/" {
		t.Errorf("generale: %v %v", got, more)
	}
	if got, more := idx.Search("generale", "", 1); len(got) != 1 || !more {
		t.Errorf("limit: %v %v", got, more)
	}
	if got, _ := idx.Search("da", "", 10); got != nil {
		t.Errorf("two letters must not search: %v", got)
	}
	if got := SIRENQuery("552 032 534"); got != "552032534" {
		t.Errorf("SIRENQuery: %q", got)
	}
	if got := SIRENQuery("Danone 55"); got != "" {
		t.Errorf("SIRENQuery of a name: %q", got)
	}
}

func TestCompanyAndOfficerPages(t *testing.T) {
	c, err := CompanyPageFromJSON([]byte(`{"siren":"333333333","name":"X",
		"contract_count":2,"contracts":[{"amount":5,"anomaly":"aberrant"},{"amount":1000,"anomaly":""}],
		"officers":[{"id":7,"name":"A B","role":"73","has_page":true},{"id":8,"name":"C D","role":"42","has_page":false}],
		"corporate_officers":[{"siren":"444444444","name":"HOLDING","role":"30","has_page":true}]}`), "/fp")
	if err != nil {
		t.Fatal(err)
	}
	if c.Contracts[0].Amount != "" || c.Contracts[0].Caveat == "" {
		t.Errorf("an aberrant amount must not be shown: %+v", c.Contracts[0])
	}
	if c.Contracts[1].Amount == "" {
		t.Errorf("amount missing: %+v", c.Contracts[1])
	}
	want := []OfficerLine{
		{Name: "A B", Role: "Président de SAS", URL: "/fp/dirigeant/7/"},
		{Name: "C D", Role: "Fonction non précisée"},
		{Name: "HOLDING", Role: "Gérant", URL: "/fp/societe/444444444/"},
	}
	for i, w := range want {
		if c.Officers[i] != w {
			t.Errorf("officer %d: %+v, want %+v", i, c.Officers[i], w)
		}
	}
	o, err := OfficerPageFromJSON([]byte(`{"id":7,"name":"A B","offices":[{"siren":"333333333","name":"X","role":"65"}],"other_companies":2,
		"elected":{"name":"Camille EXEMPLE","slug":"camille-exemple","has_page":true},
		"mandates":[{"type":"MAIRE","place":"Ville","from":"01/01/2020","to":null,"ended":false},
			{"type":"DEPUTE","place":null,"from":"01/01/2012","to":"01/01/2017","ended":true},
			{"type":"CONSEILLER_MUNICIPAL","place":"Ville","from":"01/01/2008","to":null,"ended":true}]}`), "")
	if err != nil {
		t.Fatal(err)
	}
	if o.Offices[0].URL != "/societe/333333333/" || o.OtherCompanies != 2 || !strings.HasPrefix(o.Offices[0].Role, "Admin") {
		t.Errorf("officer page: %+v", o)
	}
	if o.ElectedURL != "/depute/camille-exemple/" || o.ElectedName != "Camille Exemple" {
		t.Errorf("elected: %q %q", o.ElectedName, o.ElectedURL)
	}
	for i, want := range []string{"depuis le 01/01/2020", "du 01/01/2012 au 01/01/2017", "à partir du 01/01/2008, fin non publiée"} {
		if o.Mandates[i].Period != want {
			t.Errorf("mandate %d: %q, want %q", i, o.Mandates[i].Period, want)
		}
	}
}

func TestPruneRemovesStaleObjects(t *testing.T) {
	sink := DirSink{Root: t.TempDir()}
	ctx := context.Background()
	for _, k := range []string{"officer/1.json", "officer/2.json", "company/1.json"} {
		if _, err := sink.Put(ctx, k, []byte("{}")); err != nil {
			t.Fatal(err)
		}
	}
	removed, err := sink.Prune("officer/", []string{"1"})
	if err != nil || removed != 1 {
		t.Fatalf("removed %d, %v", removed, err)
	}
	for key, want := range map[string]bool{"officer/1.json": true, "officer/2.json": false, "company/1.json": true} {
		if _, found, _ := sink.Get(ctx, key); found != want {
			t.Errorf("%s: found %v", key, found)
		}
	}
}
