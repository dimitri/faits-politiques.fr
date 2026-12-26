package sitegen

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"
)

// The JSON of the pages rendered on the fly (ballots, municipalities,
// companies, shareholders) is built by Postgres, in the export.* views
// (db/migrations/0217_json_views.sql, 0218_companies.sql), and written as is,
// one object per entity, to the object store (ExportViews).
//
// The views carry facts only. What the page makes of them ("adopted", group
// percentages, short title, thresholds, number formats, addresses) is derived
// here, at read time, by the code that renders the page: the static page
// (fpserve build) and the page rendered on the fly (fpserve serve) share the
// same decoder, so the only possible difference between them is the data.

// ---- ballots ----------------------------------------------------------------

type jsGroup struct {
	Name    string `json:"name"`
	Slug    string `json:"slug"`
	For     int    `json:"for"`
	Against int    `json:"against"`
	Abstain int    `json:"abstain"`
	Absent  int    `json:"absent"`
}

type jsText struct {
	Kind       string   `json:"kind"`
	Title      string   `json:"title"`
	FiledOn    string   `json:"filed_on"`
	Government bool     `json:"government"`
	Authors    []string `json:"authors"`
}

type jsLegislativeFile struct {
	Slug       string `json:"slug"`
	Title      string `json:"title"`
	ANPath     string `json:"an_path"`
	SenatePath string `json:"senate_path"`
	Government bool   `json:"government"`
	Initiators []struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	} `json:"initiators"`
	Texts        []jsText `json:"texts"`
	Promulgation *struct {
		LawCode          string  `json:"law_code"`
		JournalDate      string  `json:"journal_date"`
		PromulgationDate string  `json:"promulgation_date"`
		JournalTextID    *string `json:"journal_text_id"`
	} `json:"promulgation"`
}

type jsLink struct {
	Slug   string `json:"slug"`
	Object string `json:"object"`
}

// jsBallotPage is the "doc" column of export.ballot: the page model and the
// roll call of one ballot.
type jsBallotPage struct {
	Ballot struct {
		ID          int64  `json:"id"`
		Slug        string `json:"slug"`
		Number      string `json:"number"`
		Object      string `json:"object"`
		Date        string `json:"date"`
		Institution string `json:"institution"`
		VoteType    string `json:"vote_type"`
		Result      string `json:"result"`
		SourceUID   string `json:"source_uid"`
		For         int    `json:"for"`
		Against     int    `json:"against"`
		Abstentions int    `json:"abstentions"`
		Legislature int    `json:"legislature"`
	} `json:"ballot"`
	Groups          []jsGroup          `json:"groups"`
	LegislativeFile *jsLegislativeFile `json:"legislative_file"`
	Exposed         *struct {
		Lead   string `json:"lead"`
		Full   string `json:"full"`
		URL    string `json:"url"`
		NChars int    `json:"n_chars"`
	} `json:"exposed"`
	Previous *jsLink `json:"previous"`
	Next     *jsLink `json:"next"`
	NVotes   int     `json:"n_votes"`

	// Roll call: groups in order of first appearance, then one line per voter
	// [person id, group index, position, correction].
	VoteGroups []string `json:"vote_groups"`
	Votes      [][4]int `json:"votes"`
}

// dossierFromJSON builds the Dossier that loadDossiersOnly builds from the
// tables, with the same labels and the same addresses.
func dossierFromJSON(j *jsLegislativeFile) *Dossier {
	d := &Dossier{Slug: j.Slug, Title: j.Title, Government: j.Government}
	if j.ANPath != "" {
		d.URLAN = "https://www.assemblee-nationale.fr/dyn/17/dossiers/" + j.ANPath
	}
	switch {
	case strings.HasPrefix(j.SenatePath, "http"):
		d.URLSenate = j.SenatePath
	case j.SenatePath != "":
		d.URLSenate = "https://www.senat.fr/dossier-legislatif/" + j.SenatePath + ".html"
	}
	for _, t := range j.Texts {
		kind := t.Kind
		if fr, ok := kindFr[kind]; ok {
			kind = fr
		}
		d.Texts = append(d.Texts, TextLine{Kind: kind, Title: t.Title, DateDeposit: t.FiledOn,
			Authors: t.Authors, Government: t.Government})
	}
	for _, i := range j.Initiators {
		d.Initiators = append(d.Initiators, Initiator{Name: i.Name, Slug: i.Slug})
	}
	if p := j.Promulgation; p != nil {
		pr := &Promulgation{CodeLaw: p.LawCode, DateJO: p.JournalDate, DatePromulgation: p.PromulgationDate}
		if p.JournalTextID != nil {
			pr.TextURL = "https://www.legifrance.gouv.fr/jorf/id/" + *p.JournalTextID
		}
		d.Promulgation = pr
	}
	return d
}

// groupsFromJSON returns the per-group lines with the percentages and the
// order that groupBreakdown computes from the database. The denominator is
// the number of EXPRESSED positions: absentees are left out, since counting
// them would rank the groups by attendance.
func groupsFromJSON(gs []jsGroup) []GroupLine {
	out := make([]GroupLine, 0, len(gs))
	for _, j := range gs {
		g := GroupLine{Name: j.Name, Slug: j.Slug, For: j.For, Against: j.Against,
			Abstention: j.Abstain, Absent: j.Absent}
		if e := g.For + g.Against + g.Abstention; e > 0 {
			g.PctFor = g.For * 100 / e
			g.PctAgainst = g.Against * 100 / e
			g.PctAbst = 100 - g.PctFor - g.PctAgainst
		}
		g.Total = g.For + g.Against + g.Abstention + g.Absent
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Total != out[j].Total {
			return out[i].Total > out[j].Total
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// ModelFromJSON turns the content of ballot/<slug>.json into what the template
// reads, and returns the decoded document for its roll call (see Votes).
func (lv *Live) ModelFromJSON(b []byte) (ScrutinModel, *jsBallotPage, error) {
	var j jsBallotPage
	if err := json.Unmarshal(b, &j); err != nil {
		return ScrutinModel{}, nil, err
	}
	bj := j.Ballot
	s := Election{ID: bj.ID, Slug: bj.Slug, Number: bj.Number, Object: bj.Object, Date: bj.Date,
		Institution: bj.Institution, TypeVote: bj.VoteType, Result: bj.Result, SourceUID: bj.SourceUID,
		For: bj.For, Against: bj.Against, Abstentions: bj.Abstentions, Legislature: bj.Legislature}
	s.complete(lv.thresholds)
	if j.LegislativeFile != nil {
		s.Dossier = dossierFromJSON(j.LegislativeFile)
	}
	if e := j.Exposed; e != nil {
		s.Exposed = &ExposedReason{Lead: e.Lead, Integral: e.Full, URL: e.URL, NCharacters: e.NChars}
	}
	gs := groupsFromJSON(j.Groups)
	maxG := finishElection(&s, gs, j.NVotes)
	m := ScrutinModel{S: s, Groups: gs, NVotes: j.NVotes, MaxGroup: maxG, Src: ballotSource(lv.layout.Sources)}
	if j.Previous != nil {
		t, _ := TitleShort(j.Previous.Object)
		m.Previous = &ElectionLink{j.Previous.Slug, t}
	}
	if j.Next != nil {
		t, _ := TitleShort(j.Next.Object)
		m.Next = &ElectionLink{j.Next.Slug, t}
	}
	return m, &j, nil
}

// PeopleByID is the voter dictionary (people.json): person id -> slug and name.
type PeopleByID map[int64][2]string

// DecodePeopleByID reads people.json: [[id, slug, "Family, Given"], ...].
func DecodePeopleByID(b []byte) (PeopleByID, error) {
	var rows [][3]any
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, err
	}
	out := make(PeopleByID, len(rows))
	for _, r := range rows {
		id, ok1 := r[0].(float64)
		slug, ok2 := r[1].(string)
		name, ok3 := r[2].(string)
		if !ok1 || !ok2 || !ok3 {
			return nil, fmt.Errorf("people.json: malformed line %v", r)
		}
		out[int64(id)] = [2]string{slug, name}
	}
	return out, nil
}

// Votes rebuilds the roll call of a ballot: the lines nominalVotes reads from
// the database, in the same order, with the same labels.
func (j *jsBallotPage) VotesLines(people PeopleByID) ([]VoteLine, error) {
	positions := [...]string{"", "FOR", "AGAINST", "ABSTAIN", "ABSENT", "NON_VOTING"}
	out := make([]VoteLine, len(j.Votes))
	for i, p := range j.Votes {
		who, ok := people[int64(p[0])]
		if !ok || p[1] < 0 || p[1] >= len(j.VoteGroups) || p[2] < 0 || p[2] >= len(positions) {
			return nil, fmt.Errorf("roll call line %d outside the dictionary", i)
		}
		pos := positions[p[2]]
		out[i] = VoteLine{Slug: who[0], Name: who[1], Group: j.VoteGroups[p[1]],
			Position: pos, PositionFr: positionFr[pos], Adjusted: p[3] == 1}
	}
	return out, nil
}

// ---- municipalities ---------------------------------------------------------

type jsCouncillor struct {
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Role  string `json:"role"`
	Since string `json:"since"`
}

type jsList struct {
	Label  string  `json:"label"`
	Nuance string  `json:"nuance"`
	Votes  int     `json:"votes"`
	Seats  int     `json:"seats"`
	Share  float64 `json:"share"`
}

// jsMunicipality is the "doc" column of export.municipality.
type jsMunicipality struct {
	Code        string         `json:"code"`
	Name        string         `json:"name"`
	Population  int            `json:"population"`
	Dept        string         `json:"dept"`
	Region      string         `json:"region"`
	Mayor       *jsCouncillor  `json:"mayor"`
	Councillors []jsCouncillor `json:"councillors"`
	Finances    *struct {
		Year  int `json:"year"`
		Lines []struct {
			Code   string  `json:"code"`
			Value  float64 `json:"value"`
			Median float64 `json:"median"`
		} `json:"lines"`
	} `json:"finances"`
	Safety *struct {
		Year  int `json:"year"`
		Lines []struct {
			Code      string  `json:"code"`
			Count     int     `json:"count"`
			Rate      float64 `json:"rate"`
			Published bool    `json:"published"`
		} `json:"lines"`
	} `json:"safety"`
	Elections    map[string][]jsList `json:"elections"`
	Associations int                 `json:"associations"`
}

// MunicipalityDressing is what surrounds the facts of a municipality and that
// the database does not say as such: the addresses of neighbouring pages
// (Dept, Region, EPCI: only the site knows which pages exist), the situation
// map, the sponsorships, and which of the elected officials have a profile.
// Written by the site build (-export-bucket or -export-dir), in the separate
// municipality-dressing/ objects.
type MunicipalityDressing struct {
	Dept         Place              `json:"dept"`
	Region       Place              `json:"region"`
	EPCI         *Place             `json:"epci,omitempty"`
	NatureEPCI   string             `json:"nature_epci,omitempty"`
	Situation    *Situation         `json:"situation,omitempty"`
	Sponsorships []MayorSponsorship `json:"sponsorships,omitempty"`
	Profiles     []string           `json:"profiles,omitempty"`
}

// MunicipalityPageFromJSON assembles the PageMunicipality that
// loadPagesMunicipalities builds from the tables: same sort order, same
// labels, same formats.
func MunicipalityPageFromJSON(facts, dressing []byte) (*PageMunicipality, error) {
	var j jsMunicipality
	if err := json.Unmarshal(facts, &j); err != nil {
		return nil, err
	}
	var h MunicipalityDressing
	if len(dressing) > 0 {
		if err := json.Unmarshal(dressing, &h); err != nil {
			return nil, err
		}
	}
	profile := make(map[string]bool, len(h.Profiles))
	for _, s := range h.Profiles {
		profile[s] = true
	}
	p := &PageMunicipality{Code: j.Code, Name: j.Name, Population: j.Population,
		Dept: h.Dept, Region: h.Region, EPCI: h.EPCI, NatureEPCI: h.NatureEPCI,
		Situation: h.Situation, Sponsorships: h.Sponsorships, Associations: j.Associations}

	if m := j.Mayor; m != nil {
		p.Mayor = &ElectedMunicipality{Name: NameClean(m.Name), Slug: m.Slug, Depuis: m.Since,
			Profile: profile[m.Slug], Function: "Maire"}
	}
	for _, e := range j.Councillors {
		p.Elected = append(p.Elected, ElectedMunicipality{Name: NameClean(e.Name), Slug: e.Slug, Depuis: e.Since,
			Profile: profile[e.Slug], Function: e.Role, Order: rankFunction(e.Role)})
	}
	p.CountCouncillors = len(p.Elected)
	if p.Mayor != nil {
		p.CountCouncillors++
	}
	sortElected(p.Elected)

	if f := j.Finances; f != nil {
		p.YearFinances = f.Year
		for _, ind := range indicsMunicipality {
			for _, l := range f.Lines {
				if l.Code != ind.code {
					continue
				}
				p.Finances = append(p.Finances, IndicatorMunicipality{
					Label: ind.lib, Value: eurInhabitants(l.Value), Median: eurInhabitants(l.Median),
					Gross: l.Value, GrossMedian: l.Median})
			}
		}
	}
	if s := j.Safety; s != nil {
		p.YearSecurity = s.Year
		for _, l := range s.Lines {
			lib := labelSecurity[l.Code][0]
			if lib == "" {
				lib = l.Code
			}
			sc := SecurityMunicipality{Label: lib, Mask: !l.Published}
			if l.Published {
				sc.Rate, sc.Count = Decimal(l.Rate, 1)+" ‰", Count(l.Count)
			}
			p.Security = append(p.Security, sc)
		}
		sort.SliceStable(p.Security, func(i, k int) bool {
			return KeySort(p.Security[i].Label) < KeySort(p.Security[k].Label)
		})
	}
	lists := func(round string) []ListMunicipal {
		var out []ListMunicipal
		for _, l := range j.Elections[round] {
			out = append(out, ListMunicipal{Label: l.Label, Nuance: l.Nuance, Votes: l.Votes, Seats: l.Seats, Pct: l.Share})
		}
		sortLists(out)
		return out
	}
	r1, r2 := lists("round1"), lists("round2")
	switch {
	case len(r2) > 0:
		p.RoundFinal, p.ListsT1, p.Lists = 2, r1, r2
	case len(r1) > 0:
		p.RoundFinal, p.Lists = 1, r1
	}
	return p, nil
}

// ---- export: views -> objects -----------------------------------------------

// Sink receives the JSON objects of an export, under a key such as
// "ballot/an-17-1534.json". Put returns whether the object was written (false:
// an identical object was already there).
type Sink interface {
	Put(ctx context.Context, key string, body []byte) (bool, error)
}

// DirSink writes the objects as files under Root.
type DirSink struct{ Root string }

func (d DirSink) Put(_ context.Context, key string, body []byte) (bool, error) {
	path := filepath.Join(d.Root, filepath.FromSlash(key))
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, body) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	// Written aside then renamed: the server reads these files while an export
	// runs, and must never see half an object.
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		return false, err
	}
	return true, os.Rename(tmp, path)
}

// ExportKind describes one family of entities: the view to read, the column
// that names the object, and the prefix of its key.
type ExportKind struct {
	Name   string // "ballots", "municipalities", ...
	View   string // export.ballot
	KeyCol string // slug
	Prefix string // "ballot/"
}

// ExportKinds are the entity families, in export order.
var ExportKinds = []ExportKind{
	{"ballots", "export.ballot", "slug", "ballot/"},
	{"municipalities", "export.municipality", "code", "municipality/"},
	{"companies", "export.company", "siren", "company/"},
	{"shareholders", "export.shareholder", "slug", "shareholder/"},
	{"officers", "export.officer", "key", "officer/"},
}

// ExportOptions configures ExportViews.
type ExportOptions struct {
	Jobs  int             // parallel readers/writers (default 8)
	Kinds map[string]bool // families to export (empty: all)
}

// ExportViews reads the export.* views and puts one JSON object per entity
// into the sink: ballot/<slug>.json, municipality/<code>.json,
// company/<siren>.json, shareholder/<id>.json, plus people.json (the voter
// dictionary) and index/<family>.json (the list of keys, so that a build with
// no database can enumerate the entities).
//
// The views are plain views: the export reads the current state of the tables.
// The rows are split into Jobs shards by a hash of the key, each shard read and
// written by its own goroutine.
func ExportViews(ctx context.Context, pool *pgxpool.Pool, sink Sink, opt ExportOptions, report func(string)) error {
	if report == nil {
		report = func(string) {}
	}
	if opt.Jobs <= 0 {
		opt.Jobs = 8
	}
	for _, k := range ExportKinds {
		if len(opt.Kinds) > 0 && !opt.Kinds[k.Name] {
			continue
		}
		if err := exportKind(ctx, pool, sink, k, opt.Jobs, report); err != nil {
			return fmt.Errorf("%s: %w", k.Name, err)
		}
		if k.Name == "companies" {
			if err := exportCompanyNames(ctx, pool, sink, report); err != nil {
				return fmt.Errorf("company names: %w", err)
			}
		}
		if k.Name == "ballots" {
			if err := exportPeople(ctx, pool, sink, report); err != nil {
				return fmt.Errorf("people: %w", err)
			}
		}
	}
	return nil
}

func compact(b []byte) ([]byte, error) {
	var buf bytes.Buffer
	if err := json.Compact(&buf, b); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func exportKind(ctx context.Context, pool *pgxpool.Pool, sink Sink, k ExportKind, jobs int, report func(string)) error {
	var mu sync.Mutex
	var keys []string
	var written, total atomic.Int64
	g, gctx := errgroup.WithContext(ctx)
	for shard := 0; shard < jobs; shard++ {
		g.Go(func() error {
			rows, err := pool.Query(gctx, fmt.Sprintf(
				`SELECT %s::text, doc FROM %s WHERE abs(hashtext(%s::text)) %% $1 = $2`, k.KeyCol, k.View, k.KeyCol),
				jobs, shard)
			if err != nil {
				return err
			}
			defer rows.Close()
			var mine []string
			for rows.Next() {
				var key string
				var doc []byte
				if err := rows.Scan(&key, &doc); err != nil {
					return err
				}
				if doc, err = compact(doc); err != nil {
					return fmt.Errorf("%s: %w", key, err)
				}
				changed, err := sink.Put(gctx, k.Prefix+key+".json", doc)
				if err != nil {
					return err
				}
				if changed {
					written.Add(1)
				}
				total.Add(1)
				mine = append(mine, key)
			}
			mu.Lock()
			keys = append(keys, mine...)
			mu.Unlock()
			return rows.Err()
		})
	}
	if err := g.Wait(); err != nil {
		return err
	}
	sort.Strings(keys)
	idx, _ := json.Marshal(keys)
	if _, err := sink.Put(ctx, "index/"+k.Name+".json", idx); err != nil {
		return err
	}
	// An entity that left the view (an officer who objected, a company now not
	// to be disclosed) must not keep its object.
	// An empty view is far more likely a materialized view not yet refreshed
	// than every entity gone: nothing is removed then.
	if p, ok := sink.(pruner); ok && len(keys) > 0 {
		removed, err := p.Prune(k.Prefix, keys)
		if err != nil {
			return err
		}
		if removed > 0 {
			report(fmt.Sprintf("%s: %d stale objects removed", k.Name, removed))
		}
	}
	report(fmt.Sprintf("%s: %d entities, %d written", k.Name, total.Load(), written.Load()))
	return nil
}

// pruner is implemented by the sinks that can delete the objects of entities
// that no longer exist.
type pruner interface {
	Prune(prefix string, keys []string) (removed int, err error)
}

// Prune deletes the objects under prefix whose key is not listed.
func (d DirSink) Prune(prefix string, keys []string) (int, error) {
	keep := make(map[string]bool, len(keys))
	for _, k := range keys {
		keep[k+".json"] = true
	}
	dir := filepath.Join(d.Root, filepath.FromSlash(prefix))
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, e := range entries {
		if e.IsDir() || keep[e.Name()] || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}

func exportCompanyNames(ctx context.Context, pool *pgxpool.Pool, sink Sink, report func(string)) error {
	var doc []byte
	if err := pool.QueryRow(ctx, `SELECT coalesce(jsonb_agg(jsonb_build_array(siren, name) ORDER BY siren), '[]') FROM export.company_name`).Scan(&doc); err != nil {
		return err
	}
	doc, err := compact(doc)
	if err != nil {
		return err
	}
	changed, err := sink.Put(ctx, CompanyNamesKey, doc)
	if err != nil {
		return err
	}
	report(fmt.Sprintf("%s: %d bytes, written: %v", CompanyNamesKey, len(doc), changed))
	return nil
}

func exportPeople(ctx context.Context, pool *pgxpool.Pool, sink Sink, report func(string)) error {
	var doc []byte
	if err := pool.QueryRow(ctx, `SELECT doc FROM export.people`).Scan(&doc); err != nil {
		return err
	}
	doc, err := compact(doc)
	if err != nil {
		return err
	}
	changed, err := sink.Put(ctx, "people.json", doc)
	if err != nil {
		return err
	}
	report(fmt.Sprintf("people.json: %d bytes, written: %v", len(doc), changed))
	return nil
}

// ExportMunicipalityDressing writes municipality-dressing/<code>.json: what the
// database does not say (see MunicipalityDressing). Called by the site build,
// which already has everything in memory.
func ExportMunicipalityDressing(ctx context.Context, sink Sink, pages map[string]*PageMunicipality) error {
	codes := make([]string, 0, len(pages))
	for c := range pages {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	for _, c := range codes {
		pc := pages[c]
		h := MunicipalityDressing{Dept: pc.Dept, Region: pc.Region, EPCI: pc.EPCI, NatureEPCI: pc.NatureEPCI,
			Situation: pc.Situation, Sponsorships: pc.Sponsorships}
		if pc.Mayor != nil && pc.Mayor.Profile {
			h.Profiles = append(h.Profiles, pc.Mayor.Slug)
		}
		for _, e := range pc.Elected {
			if e.Profile {
				h.Profiles = append(h.Profiles, e.Slug)
			}
		}
		sort.Strings(h.Profiles)
		b, err := json.Marshal(h)
		if err != nil {
			return err
		}
		if _, err := sink.Put(ctx, "municipality-dressing/"+c+".json", b); err != nil {
			return err
		}
	}
	return nil
}
