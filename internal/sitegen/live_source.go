package sitegen

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"
)

// Source is where the JSON of the pages come from: a directory (DirSource) or
// an object store (HTTPSource, or the server's cached source). Keys are those
// of the export: "ballot/an-17-1534.json", "municipality/75056.json", "people.json".
type Source interface {
	Read(ctx context.Context, key string) ([]byte, error)
}

// ErrNotFound means the key does not exist in the source.
var ErrNotFound = errors.New("data not found")

// DirSource reads the JSON from a directory (the data/ of an export).
type DirSource struct{ Root string }

func (d DirSource) Read(_ context.Context, key string) ([]byte, error) {
	if strings.Contains(key, "..") {
		return nil, ErrNotFound
	}
	b, err := os.ReadFile(filepath.Join(d.Root, filepath.FromSlash(key)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotFound
	}
	return b, err
}

// HTTPSource reads the JSON from a publicly readable object store
// (http://s3:8333/fp-data).
type HTTPSource struct {
	Base   string
	Client *http.Client
}

func (h HTTPSource) Read(ctx context.Context, key string) ([]byte, error) {
	c := h.Client
	if c == nil {
		c = &http.Client{Timeout: 15 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(h.Base, "/")+"/"+key, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return io.ReadAll(resp.Body)
	case http.StatusNotFound, http.StatusForbidden:
		io.Copy(io.Discard, resp.Body)
		return nil, ErrNotFound
	}
	io.Copy(io.Discard, resp.Body)
	return nil, fmt.Errorf("%s: %s", key, resp.Status)
}

// OpenSource takes a local path or an http(s) URL.
func OpenSource(s string) Source {
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		return HTTPSource{Base: s}
	}
	return DirSource{Root: s}
}

type loadedPeople struct {
	m   PeopleByID
	end time.Time
}

// people returns the voter dictionary (people.json). It is re-read every ten
// minutes: a person's id never changes, so a stale copy only lacks the newest
// voters.
func (lv *Live) people(ctx context.Context, src Source) (PeopleByID, error) {
	if p := lv.peopleCache.Load(); p != nil && time.Now().Before(p.end) {
		return p.m, nil
	}
	b, err := src.Read(ctx, "people.json")
	if err != nil {
		return nil, err
	}
	m, err := DecodePeopleByID(b)
	if err != nil {
		return nil, err
	}
	lv.peopleCache.Store(&loadedPeople{m: m, end: time.Now().Add(10 * time.Minute)})
	return m, nil
}

func (lv *Live) ballotDoc(ctx context.Context, src Source, slug string) (ScrutinModel, *jsBallotPage, error) {
	b, err := src.Read(ctx, "ballot/"+slug+".json")
	if errors.Is(err, ErrNotFound) {
		return ScrutinModel{}, nil, ErrUnknownBallot
	}
	if err != nil {
		return ScrutinModel{}, nil, err
	}
	return lv.ModelFromJSON(b)
}

// BallotSSR renders the complete page of a ballot, roll call included, from
// ballot/<slug>.json alone, with no database. Same HTML as the static build.
func (lv *Live) BallotSSR(ctx context.Context, src Source, slug string) ([]byte, error) {
	m, doc, err := lv.ballotDoc(ctx, src, slug)
	if err != nil {
		return nil, err
	}
	var votes []VoteLine
	if len(doc.Votes) > 0 {
		people, err := lv.people(ctx, src)
		if err != nil {
			return nil, err
		}
		if votes, err = doc.VotesLines(people); err != nil {
			return nil, err
		}
	}
	return lv.Render(m, votes, false, "", "")
}

// BallotThin renders the page without its roll call, which the browser fills
// in by reading ballot/<slug>.json and people.json (web/assets/site.js). base
// is the public prefix of the data.
func (lv *Live) BallotThin(ctx context.Context, src Source, slug, base string) ([]byte, error) {
	m, _, err := lv.ballotDoc(ctx, src, slug)
	if err != nil {
		return nil, err
	}
	d := strings.TrimRight(base, "/") + "/"
	return lv.Render(m, nil, true, d+"ballot/"+slug+".json", d+"people.json")
}

// ErrUnknownMunicipality means there is no municipality with that code.
var ErrUnknownMunicipality = errors.New("unknown municipality")

// MunicipalitySSR renders the complete page of a municipality from the JSON:
// the facts (municipality/<code>.json) and the dressing (neighbouring
// addresses, map, sponsorships: municipality-dressing/<code>.json).
func (lv *Live) MunicipalitySSR(ctx context.Context, src Source, code string) ([]byte, error) {
	facts, err := src.Read(ctx, "municipality/"+code+".json")
	if errors.Is(err, ErrNotFound) {
		return nil, ErrUnknownMunicipality
	}
	if err != nil {
		return nil, err
	}
	dressing, err := src.Read(ctx, "municipality-dressing/"+code+".json")
	if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	p, err := MunicipalityPageFromJSON(facts, dressing)
	if err != nil {
		return nil, err
	}
	return lv.RenderMunicipality(p)
}

// RenderMunicipality writes the page of a municipality, with the template and
// the punctuation pass of the static build.
func (lv *Live) RenderMunicipality(p *PageMunicipality) ([]byte, error) {
	lp := lv.layout
	lp.Title = p.Name + " (" + p.Dept.Code + ")"
	lp.Description = p.Name + " (" + p.Dept.Name + ") : " + Count(p.Population) + " habitants, conseil municipal, finances et sécurité — sourcés document par document."
	return lv.renderPage(lv.tplMunicipality, struct {
		Layout
		C       *PageMunicipality
		Thin    bool
		DataSrc string
	}{lp, p, false, ""}, "/collectivites/commune/"+p.Code+"/")
}

// BuildOptions configures Build.
type BuildOptions struct {
	Out            string          // site root to write (scrutin/..., collectivites/commune/...)
	Jobs           int             // pages rendered in parallel
	Ballots        bool            // write the ballot pages
	Municipalities bool            // write the municipality pages
	Companies      bool            // write the company pages
	Shareholders   bool            // write the shareholder pages
	Officers       bool            // write the officer pages
	Only           map[string]bool // keys to write: ballot slugs, INSEE codes, SIRENs, shareholder slugs (empty: all)
}

// Build writes as static files the secondary pages that a server would render
// on the fly, from the same JSON and the same code: this is the "static only"
// build, with no server. Each page is what BallotSSR or MunicipalitySSR
// returns, written under its public address. It returns the number of pages
// written.
func (lv *Live) Build(ctx context.Context, src Source, opt BuildOptions, report func(string)) (int, error) {
	if report == nil {
		report = func(string) {}
	}
	if opt.Jobs <= 0 {
		opt.Jobs = 4
	}
	total := 0
	families := []struct {
		enabled bool
		name    string
		render  func(ctx context.Context, key string) ([]byte, error)
		dest    func(key string) string
	}{
		{opt.Ballots, "ballots",
			func(ctx context.Context, k string) ([]byte, error) { return lv.BallotSSR(ctx, src, k) },
			func(k string) string { return filepath.Join(opt.Out, "scrutin", k, "index.html") }},
		{opt.Municipalities, "municipalities",
			func(ctx context.Context, k string) ([]byte, error) { return lv.MunicipalitySSR(ctx, src, k) },
			func(k string) string { return filepath.Join(opt.Out, "collectivites", "commune", k, "index.html") }},
		{opt.Companies, "companies",
			func(ctx context.Context, k string) ([]byte, error) { return lv.CompanySSR(ctx, src, k) },
			func(k string) string { return filepath.Join(opt.Out, "societe", k, "index.html") }},
		{opt.Shareholders, "shareholders",
			func(ctx context.Context, k string) ([]byte, error) { return lv.ShareholderSSR(ctx, src, k) },
			func(k string) string { return filepath.Join(opt.Out, "actionnaire", k, "index.html") }},
		{opt.Officers, "officers",
			func(ctx context.Context, k string) ([]byte, error) { return lv.OfficerSSR(ctx, src, k) },
			func(k string) string { return filepath.Join(opt.Out, "dirigeant", k, "index.html") }},
	}
	for _, f := range families {
		if !f.enabled {
			continue
		}
		ib, err := src.Read(ctx, "index/"+f.name+".json")
		if err != nil {
			return total, fmt.Errorf("index/%s.json: %w", f.name, err)
		}
		var keys []string
		if err := json.Unmarshal(ib, &keys); err != nil {
			return total, err
		}
		g, gctx := errgroup.WithContext(ctx)
		g.SetLimit(opt.Jobs)
		var n atomic.Int64
		for _, key := range keys {
			if len(opt.Only) > 0 && !opt.Only[key] {
				continue
			}
			g.Go(func() error {
				html, err := f.render(gctx, key)
				if err != nil {
					return fmt.Errorf("%s: %w", key, err)
				}
				dest := f.dest(key)
				if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
					return err
				}
				n.Add(1)
				return os.WriteFile(dest, html, 0o644)
			})
		}
		if err := g.Wait(); err != nil {
			return total, err
		}
		total += int(n.Load())
		report(fmt.Sprintf("%s: %d pages", f.name, n.Load()))
	}
	return total, nil
}
