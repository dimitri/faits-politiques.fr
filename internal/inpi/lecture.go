package inpi

// Lecture des fiches : le format du registre (API et stock SFTP) et celui de
// l'API publique « Recherche d'entreprises ».

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// Person est une personne physique dirigeante, sans rien de plus que ce
// qu'exige une fiche.
type Person struct {
	Name, UsageName, FirstName, Month, Label string
}

// Office est une fonction dans une société.
type Office struct {
	Person                    *Person
	CompanySIREN, CompanyName string // dirigeant personne morale
	RoleCode, Role            string
	Active                    *bool
}

// Company est une société et ses dirigeants.
type Company struct {
	SIREN, Name, LegalForm, Created string
	Offices                         []Office
}

// normalize met un nom en capitales sans accent ni ponctuation : la même règle
// que la requête de rapprochement avec les élus.
func normalize(s string) string {
	// Ce que unaccent transcrit et que la décomposition Unicode laisse entier.
	s = strings.NewReplacer("œ", "oe", "Œ", "OE", "æ", "ae", "Æ", "AE", "ø", "o", "Ø", "O", "ł", "l", "Ł", "L", "ß", "ss").Replace(s)
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(t, s)
	if err != nil {
		out = s
	}
	return strings.Join(strings.FieldsFunc(strings.ToUpper(out), func(r rune) bool { return r < 'A' || r > 'Z' }), " ")
}

func title(s string) string {
	b := []rune(strings.ToLower(s))
	up := true
	for i, r := range b {
		if up && unicode.IsLetter(r) {
			b[i] = unicode.ToUpper(r)
		}
		up = r == ' ' || r == '-' || r == '\''
	}
	return string(b)
}

func newPerson(name, usage, firstNames, month string) *Person {
	first, _, _ := strings.Cut(strings.TrimSpace(firstNames), " ")
	p := &Person{Name: normalize(name), UsageName: normalize(usage), FirstName: normalize(first)}
	if len(month) >= 7 {
		p.Month = month[:7]
	}
	if p.Name == "" {
		p.Name = p.UsageName
	}
	if p.Name == "" {
		return nil
	}
	shown := name
	if usage != "" {
		shown = usage
	}
	p.Label = strings.TrimSpace(title(first) + " " + title(shown))
	return p
}

type registryRecord struct {
	SIREN     string `json:"siren"`
	Formality struct {
		SIREN          string `json:"siren"`
		FormeJuridique string `json:"formeJuridique"`
		Content        struct {
			PersonneMorale *struct {
				Identite struct {
					Entreprise struct {
						Denomination   string `json:"denomination"`
						FormeJuridique string `json:"formeJuridique"`
						DateImmat      string `json:"dateImmat"`
					} `json:"entreprise"`
				} `json:"identite"`
				Composition struct {
					Pouvoirs []struct {
						Role     string `json:"roleEntreprise"`
						Label    string `json:"libelleSecondRoleEntreprise"`
						Active   *bool  `json:"actif"`
						Individu *struct {
							Desc struct {
								Nom      string   `json:"nom"`
								NomUsage string   `json:"nomUsage"`
								Prenoms  []string `json:"prenoms"`
								Month    string   `json:"dateDeNaissance"`
							} `json:"descriptionPersonne"`
						} `json:"individu"`
						Entreprise *struct {
							SIREN        string `json:"siren"`
							Denomination string `json:"denomination"`
						} `json:"entreprise"`
					} `json:"pouvoirs"`
				} `json:"composition"`
			} `json:"personneMorale"`
			NatureCreation struct {
				DateCreation   string `json:"dateCreation"`
				FormeJuridique string `json:"formeJuridique"`
			} `json:"natureCreation"`
		} `json:"content"`
	} `json:"formality"`
}

// company convertit une fiche du registre ; faux pour ce qui n'est pas une
// personne morale (les entrepreneurs individuels ne sont pas chargés).
func (r registryRecord) company() (Company, bool) {
	siren := r.SIREN
	if siren == "" {
		siren = r.Formality.SIREN
	}
	pm := r.Formality.Content.PersonneMorale
	if len(siren) != 9 || pm == nil {
		return Company{}, false
	}
	id := pm.Identite.Entreprise
	c := Company{SIREN: siren, Name: id.Denomination, LegalForm: id.FormeJuridique,
		Created: r.Formality.Content.NatureCreation.DateCreation}
	if c.LegalForm == "" {
		c.LegalForm = r.Formality.Content.NatureCreation.FormeJuridique
	}
	if c.Created == "" {
		c.Created = id.DateImmat
	}
	for _, p := range pm.Composition.Pouvoirs {
		o := Office{RoleCode: p.Role, Role: p.Label, Active: p.Active}
		switch {
		case p.Individu != nil:
			d := p.Individu.Desc
			o.Person = newPerson(d.Nom, d.NomUsage, strings.Join(d.Prenoms, " "), d.Month)
			if o.Person == nil {
				continue
			}
			// Un libellé de second rôle ne décrit pas le rôle principal.
			o.Role = ""
		case p.Entreprise != nil && (p.Entreprise.SIREN != "" || p.Entreprise.Denomination != ""):
			o.CompanySIREN, o.CompanyName = p.Entreprise.SIREN, p.Entreprise.Denomination
			o.Role = ""
		default:
			continue
		}
		c.Offices = append(c.Offices, o)
	}
	return c, true
}

// ReadRegistry lit des fiches du registre : une seule, un tableau, ou des
// objets à la suite (un par ligne). each est appelée pour chaque société.
func ReadRegistry(r io.Reader, each func(Company) error) error {
	br := bufio.NewReaderSize(r, 1<<20)
	first, err := peekNonSpace(br)
	if err == io.EOF {
		return nil
	}
	if err != nil {
		return err
	}
	dec := json.NewDecoder(br)
	if first == '[' {
		if _, err := dec.Token(); err != nil {
			return err
		}
	}
	for dec.More() {
		var rec registryRecord
		// Un champ d'un type inattendu ne fait pas perdre la fiche : le décodeur
		// lit le reste et signale l'écart, que l'on ignore.
		var mismatch *json.UnmarshalTypeError
		if err := dec.Decode(&rec); err != nil && !errors.As(err, &mismatch) {
			return fmt.Errorf("fiche illisible : %w", err)
		}
		if c, ok := rec.company(); ok {
			if err := each(c); err != nil {
				return err
			}
		}
	}
	return nil
}

func peekNonSpace(br *bufio.Reader) (byte, error) {
	for {
		b, err := br.ReadByte()
		if err != nil {
			return 0, err
		}
		if b != ' ' && b != '\n' && b != '\r' && b != '\t' && b != 0xEF && b != 0xBB && b != 0xBF {
			return b, br.UnreadByte()
		}
	}
}

type searchAnswer struct {
	Results []struct {
		SIREN   string `json:"siren"`
		Name    string `json:"nom_raison_sociale"`
		Created string `json:"date_creation"`
		Form    string `json:"nature_juridique"`
		Offices []struct {
			Kind      string `json:"type_dirigeant"`
			Name      string `json:"nom"`
			FirstName string `json:"prenoms"`
			Month     string `json:"date_de_naissance"`
			Role      string `json:"qualite"`
			SIREN     string `json:"siren"`
			Company   string `json:"denomination"`
		} `json:"dirigeants"`
	} `json:"results"`
}

// ReadSearch lit une réponse de l'API « Recherche d'entreprises ».
func ReadSearch(r io.Reader, each func(Company) error) error {
	var a searchAnswer
	if err := json.NewDecoder(r).Decode(&a); err != nil {
		return err
	}
	for _, x := range a.Results {
		c := Company{SIREN: x.SIREN, Name: x.Name, LegalForm: x.Form, Created: x.Created}
		for _, d := range x.Offices {
			o := Office{Role: d.Role}
			if d.Kind == "personne physique" {
				// « GOUGE (PARK) » : nom de naissance et nom d'usage.
				name, usage, _ := strings.Cut(d.Name, "(")
				o.Person = newPerson(strings.TrimSpace(name), strings.Trim(usage, " )"), d.FirstName, d.Month)
				if o.Person == nil {
					continue
				}
			} else if d.SIREN != "" || d.Company != "" {
				o.CompanySIREN, o.CompanyName = d.SIREN, d.Company
			} else {
				continue
			}
			c.Offices = append(c.Offices, o)
		}
		if len(c.SIREN) == 9 {
			if err := each(c); err != nil {
				return err
			}
		}
	}
	return nil
}
