package sitegen

import "fmt"

// ParcoursCandidat : formation et parcours en quelques lignes, relus avant
// publication (data/candidats-parcours.csv).
type ParcoursCandidat struct {
	Formation, Parcours, SourceLibelle, SourceURL string
}

func loadParcoursCandidats(path string) (map[string]*ParcoursCandidat, error) {
	recs, err := lireCSVCommente(path, 6)
	if err != nil {
		return nil, err
	}
	out := map[string]*ParcoursCandidat{}
	vus := map[string]bool{}
	for _, rec := range recs {
		slug := rec[0]
		if vus[slug] {
			return nil, fmt.Errorf("%s : %s en double", path, slug)
		}
		vus[slug] = true
		switch rec[5] {
		case "A_RELIRE":
		case "RETENU":
			if rec[1] == "" || rec[2] == "" || rec[3] == "" || rec[4] == "" {
				return nil, fmt.Errorf("%s : ligne retenue incomplète pour %s", path, slug)
			}
			out[slug] = &ParcoursCandidat{Formation: rec[1], Parcours: rec[2], SourceLibelle: rec[3], SourceURL: rec[4]}
		default:
			return nil, fmt.Errorf("%s : statut %q pour %s", path, rec[5], slug)
		}
	}
	return out, nil
}
