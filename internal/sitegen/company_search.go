package sitegen

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
)

// Search of the company pages: they are not indexed by search engines and not
// listed in the sitemap, so the site has to lead to them itself. The export
// writes the list of names; the server keeps it in memory and scans it.

// CompanyNamesKey is the object holding [[siren, name], ...].
const CompanyNamesKey = "search/companies.json"

// CompanyMatch is one search result.
type CompanyMatch struct{ SIREN, Name, URL string }

// CompanyIndex is the list of company names, ready to search.
type CompanyIndex struct {
	rows []struct{ siren, name, key string }
}

// LoadCompanyIndex reads the list of names from the source.
func LoadCompanyIndex(ctx context.Context, src Source) (*CompanyIndex, error) {
	b, err := src.Read(ctx, CompanyNamesKey)
	if err != nil {
		return nil, err
	}
	var pairs [][2]string
	if err := json.Unmarshal(b, &pairs); err != nil {
		return nil, err
	}
	idx := &CompanyIndex{rows: make([]struct{ siren, name, key string }, len(pairs))}
	for i, p := range pairs {
		idx.rows[i].siren, idx.rows[i].name, idx.rows[i].key = p[0], p[1], KeySort(p[1])
	}
	sort.Slice(idx.rows, func(i, k int) bool { return idx.rows[i].key < idx.rows[k].key })
	return idx, nil
}

// SIRENQuery returns the nine digits of a query that is a SIREN, "" otherwise.
func SIRENQuery(q string) string {
	d := strings.Map(func(r rune) rune {
		if r == ' ' || r == '\u00a0' || r == '.' {
			return -1
		}
		return r
	}, q)
	if len(d) != 9 || strings.Trim(d, "0123456789") != "" {
		return ""
	}
	return d
}

// Search returns at most limit companies whose name contains every word of q,
// names starting with q first, and whether there are more.
func (ci *CompanyIndex) Search(q, root string, limit int) (out []CompanyMatch, more bool) {
	key := KeySort(q)
	words := strings.Fields(key)
	if len(strings.Join(words, "")) < 3 {
		return nil, false
	}
	var rest []CompanyMatch
next:
	for _, r := range ci.rows {
		for _, w := range words {
			if !strings.Contains(r.key, w) {
				continue next
			}
		}
		m := CompanyMatch{r.siren, r.name, root + "/societe/" + r.siren + "/"}
		switch {
		case strings.HasPrefix(r.key, key):
			out = append(out, m)
		case len(rest) <= limit:
			rest = append(rest, m)
		}
		if len(out) > limit {
			break
		}
	}
	out = append(out, rest...)
	if len(out) > limit {
		return out[:limit], true
	}
	return out, false
}

// CompanySearchPage renders /societe/ with the results of q.
func (lv *Live) CompanySearchPage(q string, matches []CompanyMatch, more bool) ([]byte, error) {
	lp := lv.layout
	lp.Title = "Rechercher une société"
	lp.Description = "Recherche par nom ou SIREN parmi les sociétés citées sur le site."
	lp.NoIndex = true
	return lv.renderPage(lv.tplSearch, struct {
		Layout
		Q       string
		Matches []CompanyMatch
		More    bool
	}{lp, q, matches, more}, "/societe/")
}
