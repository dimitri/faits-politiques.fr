package sitegen

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Une page par société où figure un candidat. L'identité vient de
// data/candidats-societes.csv, le texte de data/entreprises-candidats-notes.csv,
// le reste de data/entreprises-candidats.json (scripts/entreprises_candidats.py).

type EntrepriseCandidat struct {
	Page                     string
	Titre                    string
	Civile, Publique, Cessee bool
	SIREN                    string
	Activite, Creation       string
	Commune                  string
	Liens                    []LienCandidat
	Resume, Detention        string
	SourceLibelle, SourceURL string
	Remarque, RemarqueURL    string
	Personnes                int
	PersonnesMorales         []string
	Finances                 []FinancesEntreprise
	Gagnes, Passes           *MarchesEntreprise
	Aides                    *AidesEntreprise
	Familles                 []ComptePieces
	NombreAnnonces           int
	Annees                   string
	Annonces                 []AnnonceEntreprise
	ActesConnus              bool
	ActesNombre              int
	ActesTypes               []ComptePieces
	Actes                    []ActeEntreprise
	Releve                   string
}

type LienCandidat struct{ Slug, Nom, Role string }

type FinancesEntreprise struct{ Annee, CA, Resultat string }

type MarchesEntreprise struct {
	Nombre   int
	Total    string
	Exemples []MarcheEntreprise
}

type MarcheEntreprise struct{ Date, Objet, Partie, Montant string }

type AidesEntreprise struct {
	Nombre    int
	Total     string
	Periode   string
	Autorites []string
}

type ComptePieces struct {
	Famille string `json:"famille"`
	Nombre  int    `json:"nombre"`
}

type AnnonceEntreprise struct {
	Date, Famille, Objet, URL string
}

type ActeEntreprise struct {
	Date  string
	Types string
}

type marchesJSON struct {
	Nombre   int     `json:"nombre"`
	Total    float64 `json:"total"`
	Exemples []struct {
		Date    string   `json:"date"`
		Objet   string   `json:"objet"`
		Partie  string   `json:"partie"`
		Montant *float64 `json:"montant"`
	} `json:"exemples"`
}

type societeJSON struct {
	Page             string         `json:"page"`
	Familles         []ComptePieces `json:"familles"`
	Annees           []string       `json:"annees"`
	Personnes        int            `json:"personnes"`
	Commune          string         `json:"commune"`
	PersonnesMorales []string       `json:"personnes_morales"`
	Finances         []struct {
		Annee    string   `json:"annee"`
		CA       *float64 `json:"ca"`
		Resultat *float64 `json:"resultat_net"`
	} `json:"finances"`
	Marches struct {
		Gagnes *marchesJSON `json:"gagnes"`
		Passes *marchesJSON `json:"passes"`
	} `json:"marches"`
	Aides *struct {
		Nombre    int      `json:"nombre"`
		Total     float64  `json:"total"`
		Premiere  string   `json:"premiere"`
		Derniere  string   `json:"derniere"`
		Autorites []string `json:"autorites"`
	} `json:"aides"`
	Annonces []struct {
		Date    string `json:"date"`
		Famille string `json:"famille"`
		Objet   string `json:"objet"`
		URL     string `json:"url"`
	} `json:"annonces"`
	ActesNombre *int           `json:"actes_nombre"`
	ActesTypes  []ComptePieces `json:"actes_types"`
	Actes       []struct {
		Date  string   `json:"date"`
		Types []string `json:"types"`
	} `json:"actes"`
}

func majuscule(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

func eurosFR(v float64) string {
	if v < 0 {
		return milliersFR(int64(v-0.5)) + " €"
	}
	return milliersFR(int64(v+0.5)) + " €"
}

func dateISOFR(s string) string {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return s
	}
	return dateLongueFR(t)
}

func marchesEntreprise(m *marchesJSON) *MarchesEntreprise {
	if m == nil {
		return nil
	}
	out := &MarchesEntreprise{Nombre: m.Nombre}
	if m.Total > 0 {
		out.Total = eurosFR(m.Total)
	}
	for _, x := range m.Exemples {
		l := MarcheEntreprise{Date: dateISOFR(x.Date), Objet: strings.Join(strings.Fields(x.Objet), " "), Partie: x.Partie}
		if x.Montant != nil {
			l.Montant = eurosFR(*x.Montant)
		}
		out.Exemples = append(out.Exemples, l)
	}
	return out
}

func loadEntreprisesCandidats(dataDir string, noms map[string]string, societes map[string]*SocietesCandidat) ([]*EntrepriseCandidat, error) {
	raw, err := os.ReadFile(filepath.Join(dataDir, "entreprises-candidats.json"))
	if err != nil {
		return nil, err
	}
	var fichier struct {
		Releve   string        `json:"releve"`
		Societes []societeJSON `json:"societes"`
	}
	if err := json.Unmarshal(raw, &fichier); err != nil {
		return nil, fmt.Errorf("entreprises-candidats.json : %w", err)
	}
	donnees := map[string]societeJSON{}
	for _, s := range fichier.Societes {
		donnees[s.Page] = s
	}
	recs, err := lireCSVCommente(filepath.Join(dataDir, "entreprises-candidats-notes.csv"), 7)
	if err != nil {
		return nil, err
	}
	notes := map[string][]string{}
	for _, rec := range recs {
		notes[rec[0]] = rec
	}

	slugs := make([]string, 0, len(societes))
	for slug := range societes {
		slugs = append(slugs, slug)
	}
	sort.Strings(slugs)
	parPage := map[string]*EntrepriseCandidat{}
	var out []*EntrepriseCandidat
	for _, slug := range slugs {
		s := societes[slug]
		for _, groupe := range []struct {
			lignes           []SocieteCandidat
			civile, publique bool
		}{{s.Societes, false, false}, {s.Publiques, false, true}, {s.Civiles, true, false}} {
			for _, l := range groupe.lignes {
				lien := LienCandidat{Slug: slug, Nom: noms[slug], Role: l.Role}
				if e := parPage[l.Page]; e != nil {
					e.Liens = append(e.Liens, lien)
					continue
				}
				d, ok := donnees[l.Page]
				if !ok {
					return nil, fmt.Errorf("%s : absente de entreprises-candidats.json (lancer scripts/entreprises_candidats.py)", l.Page)
				}
				e := &EntrepriseCandidat{Page: l.Page, Civile: groupe.civile, Publique: groupe.publique,
					Cessee: l.Cessee, SIREN: l.SIREN, Activite: l.Activite, Creation: l.Creation,
					Liens: []LienCandidat{lien}, Commune: d.Commune, Personnes: d.Personnes,
					PersonnesMorales: d.PersonnesMorales, Familles: d.Familles,
					Gagnes: marchesEntreprise(d.Marches.Gagnes), Passes: marchesEntreprise(d.Marches.Passes),
					Releve: dateISOFR(fichier.Releve)}
				if groupe.civile {
					e.Titre = majuscule(l.Activite)
				} else {
					e.Titre = l.Nom
					n, ok := notes[l.Page]
					if !ok {
						return nil, fmt.Errorf("%s : absente de entreprises-candidats-notes.csv", l.Page)
					}
					e.Resume, e.Detention, e.SourceLibelle, e.SourceURL, e.Remarque, e.RemarqueURL = n[1], n[2], n[3], n[4], n[5], n[6]
				}
				for _, f := range d.Familles {
					e.NombreAnnonces += f.Nombre
				}
				if len(d.Annees) == 2 && d.Annees[0] != "" {
					e.Annees = d.Annees[0]
					if d.Annees[1] != d.Annees[0] {
						e.Annees += " – " + d.Annees[1]
					}
				}
				for _, f := range d.Finances {
					lf := FinancesEntreprise{Annee: f.Annee}
					if f.CA != nil {
						lf.CA = eurosFR(*f.CA)
					}
					if f.Resultat != nil {
						lf.Resultat = eurosFR(*f.Resultat)
					}
					e.Finances = append(e.Finances, lf)
				}
				if a := d.Aides; a != nil {
					e.Aides = &AidesEntreprise{Nombre: a.Nombre, Autorites: a.Autorites}
					if a.Total > 0 {
						e.Aides.Total = eurosFR(a.Total)
					}
					if len(a.Premiere) >= 4 && len(a.Derniere) >= 4 {
						e.Aides.Periode = a.Premiere[:4]
						if a.Derniere[:4] != a.Premiere[:4] {
							e.Aides.Periode += " – " + a.Derniere[:4]
						}
					}
				}
				for _, a := range d.Annonces {
					e.Annonces = append(e.Annonces, AnnonceEntreprise{Date: dateISOFR(a.Date), Famille: a.Famille, Objet: a.Objet, URL: a.URL})
				}
				if d.ActesNombre != nil {
					e.ActesConnus, e.ActesNombre, e.ActesTypes = true, *d.ActesNombre, d.ActesTypes
				}
				for _, a := range d.Actes {
					e.Actes = append(e.Actes, ActeEntreprise{Date: dateISOFR(a.Date), Types: strings.Join(a.Types, ", ")})
				}
				parPage[l.Page] = e
				out = append(out, e)
			}
		}
	}
	return out, nil
}

// GroupeEntreprises : les sociétés d'un candidat, pour la page d'index.
type GroupeEntreprises struct {
	Slug, Nom   string
	Entreprises []*EntrepriseCandidat
}

func buildEntreprisesCandidats(e *environment, candidats []*Candidate, societes map[string]*SocietesCandidat) error {
	noms, tri := map[string]string{}, map[string]string{}
	for _, c := range candidats {
		noms[c.Slug] = c.FirstName + " " + c.Name
		tri[c.Slug] = strings.ToLower(c.Name)
	}
	entreprises, err := loadEntreprisesCandidats(e.dataDir, noms, societes)
	if err != nil {
		return err
	}
	groupes := map[string]*GroupeEntreprises{}
	var index []*GroupeEntreprises
	tp := e.page("entreprise-candidat.gohtml")
	for _, ent := range entreprises {
		l := e.layout
		l.Title = ent.Titre
		if ent.Civile {
			l.Title += " (" + ent.Liens[0].Nom
			if ent.Creation != "" {
				l.Title += ", " + ent.Creation
			}
			l.Title += ")"
		}
		l.Description = fmt.Sprintf("%s : ce que les sources publiques disent de cette société où figure %s, candidat à la présidentielle 2027.", ent.Titre, ent.Liens[0].Nom)
		if err := e.writeSection("fiches", tp, filepath.Join(e.out, "entreprise", ent.Page, "index.html"), struct {
			Layout
			E *EntrepriseCandidat
		}{l, ent}); err != nil {
			return err
		}
		for _, lien := range ent.Liens {
			g := groupes[lien.Slug]
			if g == nil {
				g = &GroupeEntreprises{Slug: lien.Slug, Nom: lien.Nom}
				groupes[lien.Slug] = g
				index = append(index, g)
			}
			g.Entreprises = append(g.Entreprises, ent)
		}
	}
	sort.Slice(index, func(i, j int) bool { return tri[index[i].Slug] < tri[index[j].Slug] })
	l := e.layout
	l.Title = "Les sociétés des candidats"
	l.Description = "Les sociétés et organismes où les candidats à la présidentielle 2027 figurent au Registre national des entreprises."
	return e.writeSection("fiches", e.page("entreprises-candidats.gohtml"), filepath.Join(e.out, "entreprise", "index.html"), struct {
		Layout
		Groupes []*GroupeEntreprises
		Total   int
	}{l, index, len(entreprises)})
}
