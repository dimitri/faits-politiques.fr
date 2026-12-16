package sitegen

import "testing"

// Chaque candidat du fichier éditorial a sa ligne PARTI — fût-ce pour dire que
// le ministère ne nomme pas son organisation —, et aucun bloc n'est inventé.
func TestNuancesMinistereCouvrentLesCandidats(t *testing.T) {
	cands, err := loadCandidates("../../data/candidats.csv", map[string]*Person{})
	if err != nil {
		t.Fatal(err)
	}
	nuances, err := loadNuancesMinistere("../../data/candidats-nuances-ministere.csv")
	if err != nil {
		t.Fatal(err)
	}
	blocs := map[string]bool{"Extrême gauche": true, "Gauche": true, "Divers": true,
		"Centre": true, "Droite": true, "Extrême droite": true}
	connus := map[string]bool{}
	for _, c := range cands {
		connus[c.Slug] = true
		n := nuances[c.Slug]
		if n == nil || (n.Parti.Bloc == "" && n.Parti.Detail == "") {
			t.Errorf("%s : ni classement du ministère, ni explication de son absence", c.Slug)
		}
	}
	for slug, n := range nuances {
		if !connus[slug] {
			t.Errorf("%s : classé mais absent de candidats.csv", slug)
		}
		if n.Parti.Bloc != "" && (!blocs[n.Parti.Bloc] || n.Parti.Code == "") {
			t.Errorf("%s : bloc %q ou code %q invalide", slug, n.Parti.Bloc, n.Parti.Code)
		}
		for _, l := range n.Listes {
			if !blocs[l.Bloc] || l.Code == "" || l.Commune == "" || l.Annee == "" {
				t.Errorf("%s : liste incomplète %+v", slug, l)
			}
		}
	}
}
