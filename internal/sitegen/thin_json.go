package sitegen

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// "Thin pages" prototype (docs/publication-dynamique-conception.md, sections 7
// and 8) and shared plumbing of the JSON export. When Active, the heaviest
// tables of the ballot and municipality pages are no longer written into the
// HTML: they are exported as JSON under data/<partition>/<revision>/, and a
// short script displays them. The HTML keeps everything that must read without
// JavaScript (title, count, positions per group, text put to the vote, the
// situation of the municipality).
//
// None of this is active by default: the published build is unchanged unless
// -thin-json is passed.
var jsonExport struct {
	Active               bool
	SampleBallots        map[string]bool // sample of ballots (empty: all)
	SampleMunicipalities map[string]bool // sample of municipalities for the HTML (empty: all)

	// Sink is the target of the output nodes (export_nodes.go) and of the
	// municipality dressing (addresses of neighbouring pages, situation map,
	// sponsorships, plus layout.json), which the server rendering on the fly
	// cannot find in the database. nil: nothing is exported. See
	// MunicipalityDressing.
	Sink Sink
	// Jobs is the number of parallel readers and writers of an export.
	Jobs int
	// SkipSecondary: do not write the ballot or municipality pages. The build
	// then only produces the main pages; the others come from fpserve (rendering
	// on the fly, or fpserve build).
	SkipSecondary bool
}

// dataRef says where to find the data of a page.
type dataRef struct{ File, People string }

// positionCode: a position is one digit in the JSON; the script knows the
// mapping (web/assets/site.js, POS).
var positionCode = map[string]int{"FOR": 1, "AGAINST": 2, "ABSTAIN": 3, "ABSENT": 4, "NON_VOTING": 5}

func ballotPartition(s Election) string {
	switch {
	case s.EstEuropean:
		return "ballots-ep"
	case s.EstSenate:
		return "ballots-senate"
	default:
		return fmt.Sprintf("ballots-assembly-%d", s.Legislature)
	}
}

func hash10(parts ...[]byte) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write(p)
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))[:10]
}

func writeJSON(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// updateRevisions merges the current revision of a partition into
// data/revisions.json, the only data file that is not immutable.
func updateRevisions(out, partition, rev string) error {
	path := filepath.Join(out, "data", "revisions.json")
	cur := map[string]string{}
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &cur)
	}
	cur[partition] = rev
	b, err := json.MarshalIndent(cur, "", " ")
	if err != nil {
		return err
	}
	return writeJSON(path, b)
}

// exportThinBallots writes, per partition (Assembly by legislature, Senate,
// European Parliament), a voter dictionary and one file per ballot:
//
//	{"g":["Group A","Group B"], "p":[[voter,group,position,correction], ...]}
//
// This is the Go-struct variant of the export, used by the thin-pages
// prototype; the published JSON come from the SQL views (ExportViews).
func exportThinBallots(out string, all []Election, votes map[int64][]VoteLine) (map[string]dataRef, error) {
	byPart := map[string][]Election{}
	for _, s := range all {
		byPart[ballotPartition(s)] = append(byPart[ballotPartition(s)], s)
	}
	refs := map[string]dataRef{}
	for part, list := range byPart {
		// Dictionary: one voter = one index, alphabetical order of the slug.
		names := map[string]string{}
		for _, s := range list {
			for _, v := range votes[s.ID] {
				names[v.Slug] = v.Name
			}
		}
		slugs := make([]string, 0, len(names))
		for sl := range names {
			slugs = append(slugs, sl)
		}
		sort.Strings(slugs)
		idx := make(map[string]int, len(slugs))
		people := make([][2]string, len(slugs))
		for i, sl := range slugs {
			idx[sl] = i
			people[i] = [2]string{sl, names[sl]}
		}
		peopleJSON, err := json.Marshal(people)
		if err != nil {
			return nil, err
		}

		files := map[string][]byte{}
		for _, s := range list {
			var groups []string
			gidx := map[string]int{}
			rows := make([][4]int, 0, len(votes[s.ID]))
			for _, v := range votes[s.ID] {
				g, ok := gidx[v.Group]
				if !ok {
					g = len(groups)
					gidx[v.Group] = g
					groups = append(groups, v.Group)
				}
				adj := 0
				if v.Adjusted {
					adj = 1
				}
				rows = append(rows, [4]int{idx[v.Slug], g, positionCode[v.Position], adj})
			}
			b, err := json.Marshal(struct {
				G []string `json:"g"`
				P [][4]int `json:"p"`
			}{groups, rows})
			if err != nil {
				return nil, err
			}
			files[s.Slug] = b
		}

		keys := make([]string, 0, len(files))
		for k := range files {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := [][]byte{peopleJSON}
		for _, k := range keys {
			parts = append(parts, []byte(k), files[k])
		}
		rev := hash10(parts...)
		dir := filepath.Join(out, "data", part, rev)
		if err := writeJSON(filepath.Join(dir, "people.json"), peopleJSON); err != nil {
			return nil, err
		}
		for k, b := range files {
			if err := writeJSON(filepath.Join(dir, k+".json"), b); err != nil {
				return nil, err
			}
			refs[k] = dataRef{
				File:   "/data/" + part + "/" + rev + "/" + k + ".json",
				People: "/data/" + part + "/" + rev + "/people.json",
			}
		}
		if err := updateRevisions(out, part, rev); err != nil {
			return nil, err
		}
	}
	return refs, nil
}

// exportThinMunicipalities writes one file per municipality (council, lists,
// finances, recorded offences) and returns its address. A single partition,
// "municipalities-thin" ("municipalities" is the one of the SQL views, see
// json_views.go).
func exportThinMunicipalities(out string, pages map[string]*PageMunicipality) (map[string]string, error) {
	type row = []any
	files := make(map[string][]byte, len(pages))
	codes := make([]string, 0, len(pages))
	for code, pc := range pages {
		codes = append(codes, code)
		var d struct {
			E []row `json:"e,omitempty"` // council: name, slug, profile, function, since
			L []row `json:"l,omitempty"` // lists of the deciding round
			T []row `json:"t,omitempty"` // lists of the first round
			F []row `json:"f,omitempty"` // finances
			S []row `json:"s,omitempty"` // recorded offences
		}
		for _, e := range pc.Elected {
			prof := 0
			if e.Profile {
				prof = 1
			}
			d.E = append(d.E, row{e.Name, e.Slug, prof, e.Function, e.Depuis})
		}
		for _, l := range pc.Lists {
			d.L = append(d.L, row{l.Label, l.Nuance, l.Votes, l.Pct, l.Seats})
		}
		for _, l := range pc.ListsT1 {
			d.T = append(d.T, row{l.Label, l.Nuance, l.Votes, l.Pct})
		}
		for _, f := range pc.Finances {
			d.F = append(d.F, row{f.Label, f.Value, f.Median})
		}
		for _, s := range pc.Security {
			m := 0
			if s.Mask {
				m = 1
			}
			d.S = append(d.S, row{s.Label, m, s.Count, s.Rate})
		}
		b, err := json.Marshal(d)
		if err != nil {
			return nil, err
		}
		files[code] = b
	}
	sort.Strings(codes)
	var parts [][]byte
	for _, c := range codes {
		parts = append(parts, []byte(c), files[c])
	}
	rev := hash10(parts...)
	refs := make(map[string]string, len(files))
	for c, b := range files {
		if err := writeJSON(filepath.Join(out, "data", "municipalities-thin", rev, c+".json"), b); err != nil {
			return nil, err
		}
		refs[c] = "/data/municipalities-thin/" + rev + "/" + c + ".json"
	}
	if err := updateRevisions(out, "municipalities-thin", rev); err != nil {
		return nil, err
	}
	return refs, nil
}

// parseSample splits "a,b,c" into a set; empty for "".
func parseSample(s string) map[string]bool {
	m := map[string]bool{}
	for _, x := range strings.Split(s, ",") {
		if x = strings.TrimSpace(x); x != "" {
			m[x] = true
		}
	}
	return m
}

// PartitionOfSlug returns the data partition of a ballot from its slug
// (an-17-1534 -> ballots-assembly-17). Empty if the slug is not one.
func PartitionOfSlug(slug string) string {
	switch {
	case strings.HasPrefix(slug, "pe-"):
		return "ballots-ep"
	case strings.HasPrefix(slug, "senat-"):
		return "ballots-senate"
	case strings.HasPrefix(slug, "an-"):
		parts := strings.SplitN(slug, "-", 3)
		if len(parts) == 3 {
			return "ballots-assembly-" + parts[1]
		}
	}
	return ""
}

// People is the voter dictionary of a partition (people.json), decoded once and
// shared: it is immutable at a given revision.
type People [][2]string

// DecodePeople reads people.json.
func DecodePeople(b []byte) (People, error) {
	var p People
	return p, json.Unmarshal(b, &p)
}

// VotesFromJSON rebuilds the roll call of a ballot from its JSON file: the
// reverse of the export, giving back exactly the lines nominalVotes reads from
// the database (same order, same labels).
func VotesFromJSON(votesJSON []byte, people People) ([]VoteLine, error) {
	var d struct {
		G []string `json:"g"`
		P [][4]int `json:"p"`
	}
	if err := json.Unmarshal(votesJSON, &d); err != nil {
		return nil, err
	}
	positions := [...]string{"", "FOR", "AGAINST", "ABSTAIN", "ABSENT", "NON_VOTING"}
	out := make([]VoteLine, len(d.P))
	for i, p := range d.P {
		if p[0] < 0 || p[0] >= len(people) || p[1] < 0 || p[1] >= len(d.G) || p[2] < 0 || p[2] >= len(positions) {
			return nil, fmt.Errorf("line %d outside the dictionary", i)
		}
		pos := positions[p[2]]
		out[i] = VoteLine{Slug: people[p[0]][0], Name: people[p[0]][1], Group: d.G[p[1]],
			Position: pos, PositionFr: positionFr[pos], Adjusted: p[3] == 1}
	}
	return out, nil
}
