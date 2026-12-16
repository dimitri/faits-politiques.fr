package sitegen

import "testing"

func TestAssembleDeclaration(t *testing.T) {
	m := func(v float64) *float64 { return &v }
	d := assembleDeclaration([]ligneDeclaration{
		{bloc: "activProfCinqDerniereDto", element: 0, employeur: "Alpha", description: "Formateur", annee: 2024, montant: m(15473), debut: "05/2023"},
		{bloc: "activProfCinqDerniereDto", element: 0, employeur: "Alpha", description: "Formateur", annee: 2023, montant: m(5585), debut: "05/2023"},
		{bloc: "activProfCinqDerniereDto", element: 0, employeur: "Alpha", description: "Formateur", debut: "05/2023"},
		{bloc: "activProfConjointDto", element: 0, employeur: "Autre personne"},
		{bloc: "activCollaborateursDto", element: 0, description: "Assistant"},
		{bloc: "participationFinanciereDto", element: 0, employeur: "SCI [Données non publiées]", parts: "130000", capital: "11", valeur: "130000"},
		{bloc: "mandatElectifDto", element: 0, description: "Conseillère municipale", annee: 2024, montant: m(0)},
	})
	if len(d.Blocs) != 2 {
		t.Fatalf("le conjoint et les collaborateurs ne sont pas affichés : %+v", d.Blocs)
	}
	a := d.Blocs[0].Elements
	if len(a) != 1 || len(a[0].Revenus) != 2 || a[0].Revenus[0] != "2023 : 5 585 €" || a[0].Periode != "depuis 05/2023" {
		t.Errorf("activité mal assemblée : %+v", a)
	}
	if e := d.Blocs[1].Elements[0]; !e.SansRevenu || len(e.Revenus) != 0 {
		t.Errorf("mandat non rémunéré mal assemblé : %+v", e)
	}
	if len(d.Parts) != 1 || d.Parts[0].Capital != "11 %" || d.Parts[0].Valeur != "130 000 €" || d.Parts[0].Societe != "SCI [non publié]" {
		t.Errorf("participation mal assemblée : %+v", d.Parts)
	}
}

// Les deux fichiers éditoriaux ne désignent que des candidats connus, et une
// société civile n'y porte jamais de nom.
func TestFichiersInteretsEtSocietes(t *testing.T) {
	cands, err := loadCandidates("../../data/candidats.csv", map[string]*Person{})
	if err != nil {
		t.Fatal(err)
	}
	connus := map[string]bool{}
	for _, c := range cands {
		connus[c.Slug] = true
	}
	recs, err := lireCSVCommente("../../data/candidats-hatvp.csv", 4)
	if err != nil {
		t.Fatal(err)
	}
	for _, rec := range recs {
		if !connus[rec[0]] {
			t.Errorf("candidats-hatvp.csv : %s absent de candidats.csv", rec[0])
		}
	}
	s, err := loadSocietesCandidats("../../data/candidats-societes.csv")
	if err != nil {
		t.Fatal(err)
	}
	for slug := range s {
		if !connus[slug] {
			t.Errorf("candidats-societes.csv : %s absent de candidats.csv", slug)
		}
	}
	ents, err := loadEntreprisesCandidats("../../data", map[string]string{}, s)
	if err != nil {
		t.Fatal(err)
	}
	pages := map[string]bool{}
	for _, e := range ents {
		pages[e.Page] = true
		if e.Civile && (e.SIREN != "" || e.Commune != "" || len(e.Annonces) > 0 || len(e.Actes) > 0 ||
			len(e.PersonnesMorales) > 0 || len(e.Finances) > 0 || e.Gagnes != nil || e.Passes != nil || e.Aides != nil) {
			t.Errorf("%s : une société civile porte une donnée identifiante", e.Page)
		}
	}
	for _, societes := range s {
		for _, groupe := range [][]SocieteCandidat{societes.Societes, societes.Publiques, societes.Civiles} {
			for _, l := range groupe {
				if !pages[l.Page] {
					t.Errorf("%s : pas de page", l.Page)
				}
			}
		}
	}
}
