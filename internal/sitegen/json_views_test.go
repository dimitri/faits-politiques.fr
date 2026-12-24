package sitegen

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func testLive(t *testing.T) *Live {
	t.Helper()
	return &Live{thresholds: map[string]Threshold{}, layout: Layout{Sources: []SourceInfo{{Label: "Scrutins de l'Assemblée", Attribution: "x"}}}}
}

// Group percentages, group order and the shape of the ballot are derived from
// the facts, as groupBreakdown and complete do from the database.
func TestModelFromJSON(t *testing.T) {
	lv := testLive(t)
	m, doc, err := lv.ModelFromJSON([]byte(`{
	  "ballot":{"id":7,"slug":"an-17-1","number":"1","object":"l'amendement n° 3 de M. X","date":"01/02/2025",
	    "institution":"ASSEMBLEE_NATIONALE","vote_type":"amendement","result":"ADOPTE","source_uid":"VTANR5L17V1",
	    "for":10,"against":5,"abstentions":1,"legislature":17},
	  "groups":[
	    {"name":"B","slug":"b","for":1,"against":1,"abstain":0,"absent":0},
	    {"name":"A","slug":"a","for":3,"against":1,"abstain":0,"absent":4}],
	  "legislative_file":{"slug":"d","title":"T","an_path":"DLR5L17N1","senate_path":"http://x/y",
	    "government":true,"initiators":[{"name":"N","slug":"n"}],
	    "texts":[{"kind":"PROJET_DE_LOI","title":"t","filed_on":"01/01/2025","government":true,"authors":[]}],
	    "promulgation":{"law_code":"L","journal_date":"","promulgation_date":"","journal_text_id":"JORFTEXT1"}},
	  "exposed":{"lead":"c","full":"i","url":"u","n_chars":9},
	  "previous":{"slug":"an-17-0","object":"le titre"},"next":null,"n_votes":8,
	  "vote_groups":["A","B"],"votes":[[11,0,1,0],[12,1,4,1]]}`))
	if err != nil {
		t.Fatal(err)
	}
	if m.S.Result != "adopté" || m.S.InstitutionName != "Assemblée nationale" || m.S.Expressed != 16 {
		t.Errorf("ballot badly derived: %+v", m.S)
	}
	if len(m.Groups) != 2 || m.Groups[0].Name != "A" || m.Groups[0].Total != 8 || m.Groups[0].PctFor != 75 || m.Groups[0].PctAgainst != 25 {
		t.Errorf("groups: %+v", m.Groups)
	}
	if m.MaxGroup != 8 || m.NVotes != 8 || m.S.NonVoters != 4 {
		t.Errorf("maxGroup %d, nVotes %d, non-voters %d", m.MaxGroup, m.NVotes, m.S.NonVoters)
	}
	d := m.S.Dossier
	if d == nil || d.URLAN != "https://www.assemblee-nationale.fr/dyn/17/dossiers/DLR5L17N1" || d.URLSenate != "http://x/y" ||
		d.Texts[0].Kind != "Projet de loi" || d.Promulgation == nil || d.Promulgation.TextURL != "https://www.legifrance.gouv.fr/jorf/id/JORFTEXT1" {
		t.Errorf("legislative file: %+v", d)
	}
	if m.S.Exposed == nil || m.S.Exposed.NCharacters != 9 || m.Previous == nil || m.Previous.Slug != "an-17-0" || m.Next != nil {
		t.Errorf("statement or neighbours: %+v %+v %+v", m.S.Exposed, m.Previous, m.Next)
	}

	// The roll call: persons by id, groups and positions by index.
	people, err := DecodePeopleByID([]byte(`[[11,"ada","Lovelace, Ada"],[12,"alan","Turing, Alan"]]`))
	if err != nil {
		t.Fatal(err)
	}
	votes, err := doc.VotesLines(people)
	if err != nil {
		t.Fatal(err)
	}
	if len(votes) != 2 || votes[0].Slug != "ada" || votes[0].Group != "A" || votes[0].Position != "FOR" ||
		votes[1].Name != "Turing, Alan" || votes[1].Group != "B" || votes[1].Position != "ABSENT" || !votes[1].Adjusted {
		t.Errorf("votes: %+v", votes)
	}
	doc.Votes[0][0] = 99
	if _, err := doc.VotesLines(people); err == nil {
		t.Error("a voter missing from the dictionary must be an error")
	}
}

// A municipality: finances follow the order of the page's indicators (not the
// database's), the deciding round is the second one when there is one, masked
// counts stay masked.
func TestMunicipalityPageFromJSON(t *testing.T) {
	p, err := MunicipalityPageFromJSON([]byte(`{
	  "code":"01001","name":"L'Abergement","population":800,"dept":"01","region":"84",
	  "mayor":{"name":"Jean DUPONT","slug":"jean-dupont","since":"01/07/2020"},
	  "councillors":[{"name":"Zoé Z","slug":"zoe","role":"","since":"01/07/2020"},{"name":"Al A","slug":"al","role":"1er adjoint","since":"01/07/2020"}],
	  "finances":{"year":2023,"lines":[
	    {"code":"ofgl.dette_par_hab","value":500,"median":400},
	    {"code":"ofgl.fonctionnement_par_hab","value":900,"median":800}]},
	  "safety":{"year":2024,"lines":[
	    {"code":"cambriolages","count":0,"rate":0,"published":false}]},
	  "elections":{"round1":[{"label":"A","nuance":"LDVD","votes":10,"seats":0,"share":40},{"label":"B","nuance":"","votes":15,"seats":0,"share":60}],
	               "round2":[{"label":"B","nuance":"","votes":20,"seats":12,"share":100}]},
	  "associations":3}`), []byte(`{"dept":{"Type":"DEPARTEMENT","Code":"01","Name":"Ain","URL":"/d/"},"profiles":["al"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if p.Dept.Name != "Ain" || p.Dept.URL != "/d/" || p.Mayor == nil || p.Mayor.Function != "Maire" || p.Mayor.Profile {
		t.Errorf("places or mayor: %+v %+v", p.Dept, p.Mayor)
	}
	if p.CountCouncillors != 3 || len(p.Elected) != 2 || p.Elected[0].Slug != "al" || !p.Elected[0].Profile {
		t.Errorf("council: %+v", p.Elected)
	}
	if len(p.Finances) != 2 || p.Finances[0].Label != "Dépenses de fonctionnement" || p.Finances[1].Gross != 500 || p.YearFinances != 2023 {
		t.Errorf("finances: %+v", p.Finances)
	}
	if len(p.Security) != 1 || !p.Security[0].Mask || p.Security[0].Count != "" {
		t.Errorf("safety: %+v", p.Security)
	}
	if p.RoundFinal != 2 || len(p.Lists) != 1 || p.Lists[0].Seats != 12 || len(p.ListsT1) != 2 || p.ListsT1[0].Label != "B" {
		t.Errorf("elections: final %d, %+v, %+v", p.RoundFinal, p.Lists, p.ListsT1)
	}
	if p.Associations != 3 {
		t.Errorf("associations: %d", p.Associations)
	}
}

// Companies and shareholders: one group per date, most recent first; the larger
// holding first within a date; links to the other party's page.
func TestCompanyAndShareholderPages(t *testing.T) {
	c, err := CompanyPageFromJSON([]byte(`{
	  "siren":"378901946","name":"WORLDLINE","scope":null,"lei":null,"created_on":"01/01/1990",
	  "accounts":[{"closing":"31/12/2025","type":"K","revenue":4.2e9,"ebitda":null,"net_income":-5.1e9}],
	  "shareholders":[
	    {"shareholder":{"id":1,"slug":"bnp-paribas","name":"BNP Paribas","kind":"COMPANY","siren":"662042449","country":"FR"},
	     "as_of":"30/06/2026","pct_capital":8.5,"pct_votes":8.3,"basis":"DECLARED","source_label":"S","source_url":"http://s"},
	    {"shareholder":{"id":2,"slug":"bpifrance","name":"Bpifrance","kind":"PUBLIC_BODY","siren":null,"country":"FR"},
	     "as_of":"30/06/2026","pct_capital":10.3,"pct_votes":null,"basis":"DECLARED","source_label":"S","source_url":"http://s"},
	    {"shareholder":{"id":2,"slug":"bpifrance","name":"Bpifrance","kind":"PUBLIC_BODY","siren":null,"country":"FR"},
	     "as_of":"31/12/2025","pct_capital":5,"pct_votes":null,"basis":"DECLARED","source_label":"S","source_url":"http://s"}],
	  "holdings":[]}`), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Shareholders) != 2 || c.Shareholders[0].AsOf != "30/06/2026" || len(c.Shareholders[0].Lines) != 2 {
		t.Fatalf("shareholders by date: %+v", c.Shareholders)
	}
	if l := c.Shareholders[0].Lines; l[0].Name != "Bpifrance" || l[0].Capital != "10,3 %" || l[0].Votes != "" || l[0].URL != "/actionnaire/bpifrance/" {
		t.Errorf("lines: %+v", l)
	}
	if len(c.Accounts) != 1 || c.Accounts[0].Kind != "consolidés" || c.Accounts[0].EBITDA != "" || c.Accounts[0].Revenue != "4,2\u202fMd€" {
		t.Errorf("accounts: %q", c.Accounts)
	}
	s, err := ShareholderPageFromJSON([]byte(`{"id":3,"slug":"bnp-paribas","name":"BNP Paribas","kind":"COMPANY","siren":"662042449",
	  "lei":null,"country":"FR","note":null,"has_company_page":true,
	  "holdings":[{"company":{"siren":"378901946","name":"WORLDLINE"},"as_of":"30/06/2026","pct_capital":8.5,"pct_votes":8.3,
	               "basis":"DECLARED","source_label":"S","source_url":"http://s"}]}`), "")
	if err != nil {
		t.Fatal(err)
	}
	if s.CompanyURL != "/societe/662042449/" || len(s.Holdings) != 1 || s.Holdings[0].Lines[0].URL != "/societe/378901946/" || s.Kind != "société" {
		t.Errorf("shareholder: %+v", s)
	}
}

func TestDirSink(t *testing.T) {
	d := t.TempDir()
	sink := DirSink{Root: d}
	if ok, err := sink.Put(context.Background(), "ballot/an-1.json", []byte(`{"a":1}`)); err != nil || !ok {
		t.Fatalf("first put: %v %v", ok, err)
	}
	if ok, err := sink.Put(context.Background(), "ballot/an-1.json", []byte(`{"a":1}`)); err != nil || ok {
		t.Errorf("identical content must not be rewritten: %v %v", ok, err)
	}
	if ok, err := sink.Put(context.Background(), "ballot/an-1.json", []byte(`{"a":2}`)); err != nil || !ok {
		t.Errorf("changed content must be rewritten: %v %v", ok, err)
	}
	if st, err := os.Stat(filepath.Join(d, "ballot")); err != nil || st.Mode().Perm() != 0o755 {
		t.Errorf("directory mode: %v %v", st, err)
	}
}

func TestDirSource(t *testing.T) {
	d := t.TempDir()
	os.MkdirAll(filepath.Join(d, "municipality"), 0o755)
	os.WriteFile(filepath.Join(d, "municipality", "01001.json"), []byte(`{}`), 0o644)
	src := DirSource{Root: d}
	if b, err := src.Read(context.Background(), "municipality/01001.json"); err != nil || string(b) != `{}` {
		t.Errorf("read: %q %v", b, err)
	}
	if _, err := src.Read(context.Background(), "absent.json"); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing key: %v", err)
	}
	if _, err := src.Read(context.Background(), "../x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("key outside the root: %v", err)
	}
}
