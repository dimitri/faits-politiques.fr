package sitegen

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Pages of companies and of their shareholders, rendered from the JSON of the
// export.company and export.shareholder views (db/migrations/0218_companies.sql).
// Same principle as ballots and municipalities: the views carry facts, this file
// derives the presentation.

// ErrUnknownCompany and ErrUnknownShareholder mean there is no such page.
var (
	ErrUnknownCompany     = errors.New("unknown company")
	ErrUnknownShareholder = errors.New("unknown shareholder")
)

type jsCompanyRef struct {
	SIREN string `json:"siren"`
	Name  string `json:"name"`
}

type jsHolding struct {
	Shareholder *struct {
		ID      int64   `json:"id"`
		Slug    string  `json:"slug"`
		Name    string  `json:"name"`
		Kind    string  `json:"kind"`
		SIREN   *string `json:"siren"`
		Country *string `json:"country"`
	} `json:"shareholder"`
	Company     *jsCompanyRef `json:"company"`
	AsOf        string        `json:"as_of"`
	PctCapital  *float64      `json:"pct_capital"`
	PctVotes    *float64      `json:"pct_votes"`
	Basis       string        `json:"basis"`
	SourceLabel string        `json:"source_label"`
	SourceURL   string        `json:"source_url"`
}

type jsCompany struct {
	SIREN     string  `json:"siren"`
	Name      string  `json:"name"`
	Scope     *string `json:"scope"`
	LEI       *string `json:"lei"`
	CreatedOn *string `json:"created_on"`
	Accounts  []struct {
		Closing   string   `json:"closing"`
		Type      string   `json:"type"`
		Revenue   *float64 `json:"revenue"`
		EBITDA    *float64 `json:"ebitda"`
		NetIncome *float64 `json:"net_income"`
	} `json:"accounts"`
	Shareholders []jsHolding `json:"shareholders"`
	Holdings     []jsHolding `json:"holdings"`

	ActivityCode  *string `json:"activity_code"`
	Closed        bool    `json:"closed"`
	SizeCategory  *string `json:"size_category"`
	ContractCount int     `json:"contract_count"`
	Contracts     []struct {
		Date    *string  `json:"date"`
		Buyer   *string  `json:"buyer"`
		Subject *string  `json:"subject"`
		Amount  *float64 `json:"amount"`
		Anomaly string   `json:"anomaly"`
	} `json:"contracts"`
	AidCount int `json:"aid_count"`
	Aids     []struct {
		Date      *string  `json:"date"`
		Title     *string  `json:"title"`
		Authority *string  `json:"authority"`
		Amount    *float64 `json:"amount"`
	} `json:"aids"`
	LobbyRegister        bool `json:"lobby_register"`
	DigitalContractCount int  `json:"digital_contract_count"`
	ForeignParents       []struct {
		Group   *string `json:"group"`
		Country *string `json:"country"`
	} `json:"foreign_parents"`
	Officers []struct {
		ID      int64  `json:"id"`
		Name    string `json:"name"`
		Role    string `json:"role"`
		HasPage bool   `json:"has_page"`
	} `json:"officers"`
	CorporateOfficers []struct {
		SIREN   *string `json:"siren"`
		Name    *string `json:"name"`
		Role    string  `json:"role"`
		HasPage bool    `json:"has_page"`
	} `json:"corporate_officers"`
}

type jsShareholder struct {
	ID             int64       `json:"id"`
	Slug           string      `json:"slug"`
	Name           string      `json:"name"`
	Kind           string      `json:"kind"`
	SIREN          *string     `json:"siren"`
	LEI            *string     `json:"lei"`
	Country        *string     `json:"country"`
	Note           *string     `json:"note"`
	HasCompanyPage bool        `json:"has_company_page"`
	Holdings       []jsHolding `json:"holdings"`
}

// HoldingLine is one declared holding, ready to display.
type HoldingLine struct {
	Name        string // the other party: shareholder (company page) or held company (shareholder page)
	URL         string // its page, "" when it has none
	Kind        string
	Capital     string // "10,3 %", "" when not declared
	Votes       string
	Basis       string
	SourceLabel string
	SourceURL   string
}

// HoldingDate groups the holdings declared at one date, most recent first.
type HoldingDate struct {
	AsOf  string
	Lines []HoldingLine
}

// AccountLine is one fiscal year of published accounts.
type AccountLine struct {
	Closing, Kind, Revenue, EBITDA, NetIncome string
}

// ContractLine is one public contract the company was awarded.
type ContractLine struct{ Date, Buyer, Subject, Amount, Caveat string }

// AidLine is one public aid recorded under the company's SIREN.
type AidLine struct{ Date, Title, Authority, Amount string }

// OfficerLine is one current office in the company.
type OfficerLine struct {
	Name, Role string
	URL        string // the officer's or the company's page, "" when there is none
}

// PageCompany is what company.gohtml reads.
type PageCompany struct {
	SIREN, Name, LEI, CreatedOn string
	Followed                    bool // one of the large groups followed by the site
	Accounts                    []AccountLine
	Shareholders                []HoldingDate // who holds this company, by date
	Holdings                    []HoldingDate // what this company holds, by date

	Activity, Size       string
	Closed               bool
	ContractCount        int
	Contracts            []ContractLine
	AidCount             int
	Aids                 []AidLine
	LobbyRegister        bool
	DigitalContractCount int
	ForeignParents       []string
	Officers             []OfficerLine
}

// PageShareholder is what shareholder.gohtml reads.
type PageShareholder struct {
	Name, Kind, Country, SIREN, LEI, Note, CompanyURL string
	Holdings                                          []HoldingDate
}

var kindLabels = map[string]string{
	"COMPANY": "société", "STATE": "État", "PUBLIC_BODY": "organisme public", "FUND": "fonds", "GROUP": "groupe",
}

var basisLabels = map[string]string{
	"DECLARED":           "déclaré par la société",
	"THRESHOLD_CROSSING": "franchissement de seuil",
	"REGISTER":           "registre public",
}

var accountKinds = map[string]string{"K": "consolidés", "C": "sociaux", "S": "sociaux simplifiés"}

func pctLabel(v *float64) string {
	if v == nil {
		return ""
	}
	return Decimal(*v, 1) + " %"
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// groupByDate turns holdings (already sorted most recent first by the view)
// into one group per date. party chooses which side is displayed.
func groupByDate(rows []jsHolding, party func(h jsHolding) (name, url, kind string)) []HoldingDate {
	var out []HoldingDate
	for _, h := range rows {
		name, url, kind := party(h)
		line := HoldingLine{Name: name, URL: url, Kind: kindLabels[kind], Capital: pctLabel(h.PctCapital),
			Votes: pctLabel(h.PctVotes), Basis: basisLabels[h.Basis], SourceLabel: h.SourceLabel, SourceURL: h.SourceURL}
		if n := len(out); n > 0 && out[n-1].AsOf == h.AsOf {
			out[n-1].Lines = append(out[n-1].Lines, line)
		} else {
			out = append(out, HoldingDate{AsOf: h.AsOf, Lines: []HoldingLine{line}})
		}
	}
	return out
}

// CompanyPageFromJSON assembles the page of a company; root is the URL prefix
// of the site, for the links to the shareholder and company pages.
func CompanyPageFromJSON(b []byte, root string) (*PageCompany, error) {
	var j jsCompany
	if err := json.Unmarshal(b, &j); err != nil {
		return nil, err
	}
	p := &PageCompany{SIREN: j.SIREN, Name: j.Name, LEI: str(j.LEI), CreatedOn: str(j.CreatedOn), Followed: j.Scope != nil}
	for _, a := range j.Accounts {
		l := AccountLine{Closing: a.Closing, Kind: accountKinds[a.Type]}
		if a.Revenue != nil {
			l.Revenue = Amount(*a.Revenue)
		}
		if a.EBITDA != nil {
			l.EBITDA = Amount(*a.EBITDA)
		}
		if a.NetIncome != nil {
			l.NetIncome = Amount(*a.NetIncome)
		}
		p.Accounts = append(p.Accounts, l)
	}
	p.Shareholders = groupByDate(j.Shareholders, func(h jsHolding) (string, string, string) {
		s := h.Shareholder
		return s.Name, root + "/actionnaire/" + s.Slug + "/", s.Kind
	})
	p.Holdings = groupByDate(j.Holdings, func(h jsHolding) (string, string, string) {
		return h.Company.Name, root + "/societe/" + h.Company.SIREN + "/", ""
	})
	p.Activity, p.Size, p.Closed = str(j.ActivityCode), sizeLabels[str(j.SizeCategory)], j.Closed
	p.ContractCount, p.AidCount = j.ContractCount, j.AidCount
	p.LobbyRegister, p.DigitalContractCount = j.LobbyRegister, j.DigitalContractCount
	for _, c := range j.Contracts {
		l := ContractLine{Date: str(c.Date), Buyer: str(c.Buyer), Subject: str(c.Subject)}
		// An amount the source itself makes implausible is not shown.
		switch {
		case c.Anomaly == "aberrant":
			l.Caveat = "montant incohérent dans la source"
		case c.Amount != nil:
			l.Amount = Amount(*c.Amount)
			if c.Anomaly == "suspect" {
				l.Caveat = "montant à vérifier"
			}
		}
		p.Contracts = append(p.Contracts, l)
	}
	for _, a := range j.Aids {
		l := AidLine{Date: str(a.Date), Title: str(a.Title), Authority: str(a.Authority)}
		if a.Amount != nil {
			l.Amount = Amount(*a.Amount)
		}
		p.Aids = append(p.Aids, l)
	}
	for _, f := range j.ForeignParents {
		label := str(f.Group)
		if c := str(f.Country); c != "" {
			label += " (" + c + ")"
		}
		p.ForeignParents = append(p.ForeignParents, label)
	}
	for _, o := range j.Officers {
		l := OfficerLine{Name: o.Name, Role: officeLabel(o.Role)}
		if o.HasPage {
			l.URL = fmt.Sprintf("%s/dirigeant/%d/", root, o.ID)
		}
		p.Officers = append(p.Officers, l)
	}
	for _, o := range j.CorporateOfficers {
		l := OfficerLine{Name: str(o.Name), Role: officeLabel(o.Role)}
		if o.HasPage && o.SIREN != nil {
			l.URL = root + "/societe/" + *o.SIREN + "/"
		}
		p.Officers = append(p.Officers, l)
	}
	// Within a date, the largest holding first, ties by name.
	for _, g := range p.Shareholders {
		sortHoldingLines(g.Lines)
	}
	return p, nil
}

func sortHoldingLines(l []HoldingLine) {
	sort.SliceStable(l, func(i, k int) bool {
		a, b := l[i].Capital, l[k].Capital
		if a != b && a != "" && b != "" {
			return parsePct(a) > parsePct(b)
		}
		return KeySort(l[i].Name) < KeySort(l[k].Name)
	})
}

func parsePct(s string) float64 {
	s = strings.TrimSuffix(strings.ReplaceAll(strings.ReplaceAll(s, ",", "."), " ", ""), " %")
	var v float64
	fmt.Sscanf(s, "%f", &v)
	return v
}

// ShareholderPageFromJSON assembles the page of a shareholder.
func ShareholderPageFromJSON(b []byte, root string) (*PageShareholder, error) {
	var j jsShareholder
	if err := json.Unmarshal(b, &j); err != nil {
		return nil, err
	}
	p := &PageShareholder{Name: j.Name, Kind: kindLabels[j.Kind], Country: str(j.Country), SIREN: str(j.SIREN),
		LEI: str(j.LEI), Note: str(j.Note)}
	if j.HasCompanyPage && j.SIREN != nil {
		p.CompanyURL = root + "/societe/" + *j.SIREN + "/"
	}
	p.Holdings = groupByDate(j.Holdings, func(h jsHolding) (string, string, string) {
		return h.Company.Name, root + "/societe/" + h.Company.SIREN + "/", ""
	})
	return p, nil
}

// CompanySSR renders the page of a company from company/<siren>.json.
func (lv *Live) CompanySSR(ctx context.Context, src Source, siren string) ([]byte, error) {
	b, err := src.Read(ctx, "company/"+siren+".json")
	if errors.Is(err, ErrNotFound) {
		return nil, ErrUnknownCompany
	}
	if err != nil {
		return nil, err
	}
	p, err := CompanyPageFromJSON(b, lv.layout.Root)
	if err != nil {
		return nil, err
	}
	lp := lv.layout
	lp.Title = p.Name
	lp.NoIndex = true
	lp.Description = p.Name + " (SIREN " + p.SIREN + ") : marchés publics, aides, comptes, actionnaires et dirigeants, d'après les registres publics."
	return lv.renderPage(lv.tplCompany, struct {
		Layout
		C *PageCompany
	}{lp, p}, "/societe/"+p.SIREN+"/")
}

// ShareholderSSR renders the page of a shareholder from shareholder/<slug>.json.
func (lv *Live) ShareholderSSR(ctx context.Context, src Source, slug string) ([]byte, error) {
	b, err := src.Read(ctx, "shareholder/"+slug+".json")
	if errors.Is(err, ErrNotFound) {
		return nil, ErrUnknownShareholder
	}
	if err != nil {
		return nil, err
	}
	p, err := ShareholderPageFromJSON(b, lv.layout.Root)
	if err != nil {
		return nil, err
	}
	lp := lv.layout
	lp.Title = p.Name + " : participations déclarées"
	lp.NoIndex = true
	lp.Description = "Participations déclarées de " + p.Name + " au capital de sociétés, avec la date et la source de chacune."
	return lv.renderPage(lv.tplShareholder, struct {
		Layout
		S *PageShareholder
	}{lp, p}, "/actionnaire/"+slug+"/")
}

// renderPage writes a page with the punctuation pass and the canonical address
// of the static build.
func (lv *Live) renderPage(t *template.Template, data any, path string) ([]byte, error) {
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "base", data); err != nil {
		return nil, err
	}
	return bytes.ReplaceAll(shareRepeatedPaths(fixTypography(buf.Bytes())), []byte(placeholderCanonical),
		[]byte(lv.layout.CanonicalBase+path)), nil
}

// ---- view source: the same objects, read straight from the views -------------

// ViewSource serves the JSON objects of an export by reading the export.* views
// of the database: no object store, nothing to publish, always current. Keys
// the database does not hold (the municipality dressing, layout) come from
// Fallback when there is one.
type ViewSource struct {
	Pool     *pgxpool.Pool
	Fallback Source
}

var viewKeys = []struct{ prefix, query string }{
	{"ballot/", `SELECT doc FROM export.ballot WHERE slug = $1`},
	{"municipality/", `SELECT doc FROM export.municipality WHERE code = $1`},
	{"company/", `SELECT doc FROM export.company WHERE siren = $1`},
	{"officer/", `SELECT doc FROM export.officer WHERE key = $1`},
	{"shareholder/", `SELECT doc FROM export.shareholder WHERE slug = $1`},
}

func (v ViewSource) Read(ctx context.Context, key string) ([]byte, error) {
	if key == "people.json" {
		var doc []byte
		if err := v.Pool.QueryRow(ctx, `SELECT doc FROM export.people`).Scan(&doc); err != nil {
			return nil, err
		}
		return doc, nil
	}
	for _, k := range viewKeys {
		if !strings.HasPrefix(key, k.prefix) || !strings.HasSuffix(key, ".json") {
			continue
		}
		id := strings.TrimSuffix(strings.TrimPrefix(key, k.prefix), ".json")
		var doc []byte
		err := v.Pool.QueryRow(ctx, k.query, id).Scan(&doc)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return doc, err
	}
	if v.Fallback != nil {
		return v.Fallback.Read(ctx, key)
	}
	return nil, ErrNotFound
}
