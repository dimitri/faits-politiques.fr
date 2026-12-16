package sitegen

import "testing"

func TestFichierParcours(t *testing.T) {
	cands, err := loadCandidates("../../data/candidats.csv", map[string]*Person{})
	if err != nil {
		t.Fatal(err)
	}
	connus := map[string]bool{}
	for _, c := range cands {
		connus[c.Slug] = true
	}
	if _, err := loadParcoursCandidats("../../data/candidats-parcours.csv"); err != nil {
		t.Fatal(err)
	}
	recs, err := lireCSVCommente("../../data/candidats-parcours.csv", 6)
	if err != nil {
		t.Fatal(err)
	}
	for _, rec := range recs {
		if !connus[rec[0]] {
			t.Errorf("candidats-parcours.csv : %s absent de candidats.csv", rec[0])
		}
	}
}
