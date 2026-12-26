package sitegen

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// Pages of the officers of cited companies who are matched to a political
// mandate, rendered from the JSON of the export.officer view
// (db/migrations/0219_company_pages.sql). They carry natural persons: the name,
// the functions, the companies and the mandates, and noindex.

// ErrUnknownOfficer means there is no such page.
var ErrUnknownOfficer = errors.New("unknown officer")

// officeLabels are the role codes of the national business register, with the
// labels the public company directory (annuaire-entreprises) gives them.
var officeLabels = map[string]string{
	"11": "Membre",
	"13": "Contrôleur de gestion",
	"28": "Gérant et associé indéfiniment et solidairement responsable",
	"29": "Gérant et associé indéfiniment responsable",
	"30": "Gérant",
	"40": "Liquidateur",
	"41": "Associé unique (participe à l'activité de l'EURL)",
	"51": "Président du conseil d'administration",
	"53": "Directeur général",
	"60": "Président du conseil d'administration et directeur général",
	"61": "Président du conseil de surveillance",
	"63": "Membre du directoire",
	"64": "Membre du conseil de surveillance",
	"65": "Administrateur",
	"66": "Personne ayant le pouvoir d'engager à titre habituel la société",
	"67": "Personne ayant le pouvoir d'engager l'établissement",
	"70": "Directeur général délégué",
	"73": "Président de SAS",
	"74": "Associé indéfiniment et solidairement responsable",
	"75": "Associé indéfiniment responsable",
	"77": "Représentant fiscal d'une entreprise étrangère",
	"99": "Autre fonction",
}

func officeLabel(code string) string {
	if l := officeLabels[code]; l != "" {
		return l
	}
	return "Fonction non précisée"
}

var sizeLabels = map[string]string{
	"PME": "petite ou moyenne entreprise", "ETI": "entreprise de taille intermédiaire", "GE": "grande entreprise",
}

type jsOfficer struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Elected struct {
		Name    string `json:"name"`
		Slug    string `json:"slug"`
		HasPage bool   `json:"has_page"`
	} `json:"elected"`
	Mandates []struct {
		Type  string  `json:"type"`
		Place *string `json:"place"`
		From  *string `json:"from"`
		To    *string `json:"to"`
		Ended bool    `json:"ended"`
	} `json:"mandates"`
	Offices []struct {
		SIREN string `json:"siren"`
		Name  string `json:"name"`
		Role  string `json:"role"`
	} `json:"offices"`
	OtherCompanies int `json:"other_companies"`
}

// MandateLine is one political mandate of the matched official.
type MandateLine struct{ Label, Place, Period string }

// PageOfficer is what officer.gohtml reads.
type PageOfficer struct {
	Name           string
	Offices        []OfficerLine // Name is the company
	OtherCompanies int
	ElectedName    string // the official the officer is matched to
	ElectedURL     string // "" when the official has no page
	Mandates       []MandateLine
	Contact        string // where to object to the page, "" when not configured
}

// OfficerPageFromJSON assembles the page of an officer.
func OfficerPageFromJSON(b []byte, root string) (*PageOfficer, error) {
	var j jsOfficer
	if err := json.Unmarshal(b, &j); err != nil {
		return nil, err
	}
	p := &PageOfficer{Name: j.Name, OtherCompanies: j.OtherCompanies, Contact: os.Getenv("FP_CONTACT")}
	p.ElectedName = NameClean(j.Elected.Name)
	if j.Elected.HasPage {
		p.ElectedURL = root + "/depute/" + j.Elected.Slug + "/"
	}
	for _, m := range j.Mandates {
		l := MandateLine{Label: labelTerm(m.Type), Place: str(m.Place)}
		switch from, to := str(m.From), str(m.To); {
		case to != "":
			l.Period = "du " + from + " au " + to
		case m.Ended:
			l.Period = "à partir du " + from + ", fin non publiée"
		default:
			l.Period = "depuis le " + from
		}
		p.Mandates = append(p.Mandates, l)
	}
	for _, o := range j.Offices {
		p.Offices = append(p.Offices, OfficerLine{Name: o.Name, Role: officeLabel(o.Role), URL: root + "/societe/" + o.SIREN + "/"})
	}
	return p, nil
}

// OfficerSSR renders the page of an officer from officer/<id>.json.
func (lv *Live) OfficerSSR(ctx context.Context, src Source, id string) ([]byte, error) {
	b, err := src.Read(ctx, "officer/"+id+".json")
	if errors.Is(err, ErrNotFound) {
		return nil, ErrUnknownOfficer
	}
	if err != nil {
		return nil, err
	}
	p, err := OfficerPageFromJSON(b, lv.layout.Root)
	if err != nil {
		return nil, err
	}
	lp := lv.layout
	lp.Title = p.Name + " : mandats et fonctions dans des sociétés"
	lp.Description = fmt.Sprintf("Mandats politiques et fonctions au registre national des entreprises rapprochés au nom de %s.", p.Name)
	lp.NoIndex = true
	return lv.renderPage(lv.tplOfficer, struct {
		Layout
		O *PageOfficer
	}{lp, p}, "/dirigeant/"+id+"/")
}
