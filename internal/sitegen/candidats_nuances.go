package sitegen

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strings"
)

// Le classement des candidats par le ministère de l'Intérieur : la nuance que
// sa grille réserve à leur organisation, et celles que les préfectures ont
// attribuées aux listes municipales qu'ils conduisaient.
//
// Ce classement est montré à côté de la mesure des experts (CHES), jamais à sa
// place et jamais fondu avec elle : l'un est une décision administrative prise
// sous l'autorité d'un membre du Gouvernement, l'autre une enquête
// universitaire. La saisie et ses sources sont dans
// data/candidats-nuances-ministere.csv.

type NuanceMinistere struct {
	Code, Nuance, Bloc, Detail string
}

type ListeNuancee struct {
	Annee, Commune, Liste, Code, Nuance, Bloc string
}

type ClassementMinistere struct {
	Parti  NuanceMinistere
	Listes []ListeNuancee
}

func loadNuancesMinistere(path string) (map[string]*ClassementMinistere, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comment = '#'
	r.FieldsPerRecord = 9
	recs, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s : %w", path, err)
	}
	out := map[string]*ClassementMinistere{}
	parti := map[string]bool{}
	for i, rec := range recs {
		if i == 0 {
			continue
		}
		for j := range rec {
			rec[j] = strings.TrimSpace(rec[j])
		}
		slug := rec[0]
		c := out[slug]
		if c == nil {
			c = &ClassementMinistere{}
			out[slug] = c
		}
		switch rec[1] {
		case "PARTI":
			if parti[slug] {
				return nil, fmt.Errorf("%s : deux lignes PARTI pour %s", path, slug)
			}
			parti[slug] = true
			c.Parti = NuanceMinistere{Code: rec[5], Nuance: rec[6], Bloc: rec[7], Detail: rec[8]}
		case "LISTE":
			c.Listes = append(c.Listes, ListeNuancee{Annee: rec[2], Commune: rec[3], Liste: rec[4],
				Code: rec[5], Nuance: rec[6], Bloc: rec[7]})
		default:
			return nil, fmt.Errorf("%s : type %q inattendu pour %s", path, rec[1], slug)
		}
	}
	for _, c := range out {
		sort.SliceStable(c.Listes, func(i, j int) bool { return c.Listes[i].Annee < c.Listes[j].Annee })
	}
	return out, nil
}

// LigneMinistere : une ligne du tableau de la page 2027.
type LigneMinistere struct {
	*Candidate2027
	C          *ClassementMinistere
	GaucheCHES string // position gauche-droite CHES, vide si le parti n'est pas mesuré
}

func lignesMinistere(cands []*Candidate2027, nuances map[string]*ClassementMinistere, ech *EchelleCandidats) []LigneMinistere {
	ches := map[string]string{}
	if ech != nil {
		for _, row := range ech.Rows {
			if len(row.Values) > 0 {
				ches[row.Slug] = row.Values[0]
			}
		}
	}
	var out []LigneMinistere
	for _, k := range cands {
		if k.Withdrawn() {
			continue
		}
		out = append(out, LigneMinistere{Candidate2027: k, C: nuances[k.Slug], GaucheCHES: ches[k.Slug]})
	}
	sort.SliceStable(out, func(i, j int) bool {
		return KeySort(out[i].Name+" "+out[i].FirstName) < KeySort(out[j].Name+" "+out[j].FirstName)
	})
	return out
}
