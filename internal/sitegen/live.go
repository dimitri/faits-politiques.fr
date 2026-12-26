package sitegen

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"
)

// Live renders ballot and municipality pages on the fly, with the SAME
// template, the same functions and the same punctuation pass as the static
// build: a page rendered here and the page written by buildElections are
// byte-identical, build date aside (see docs/publication-dynamique-conception.md,
// sections 9 and 10).
//
// Two sources for the data of a ballot page:
//   - the database (ModelFromDB): the server queries the materialized views of
//     the mv schema, as the build does;
//   - JSON files (ModelFromJSON) read from an object store or a directory by
//     the caller: the server then has no dependency on the database.
//
// Municipality pages only come from JSON.
type Live struct {
	pool            *pgxpool.Pool // nil when the server has no database
	tpl             *template.Template
	tplMunicipality *template.Template
	tplCompany      *template.Template
	tplShareholder  *template.Template
	tplOfficer      *template.Template
	tplSearch       *template.Template
	layout          Layout
	thresholds      map[string]Threshold
	peopleCache     atomic.Pointer[loadedPeople]
}

// NewLive: tplDir is web/templates, layoutPath the layout.json written by the
// build (with -export-bucket or -export-dir), thresholdsPath data/seuils.csv. pool may be
// nil.
func NewLive(tplDir, layoutPath, thresholdsPath, root string, pool *pgxpool.Pool) (*Live, error) {
	b, err := os.ReadFile(layoutPath)
	if err != nil {
		return nil, fmt.Errorf("layout: %w", err)
	}
	var l Layout
	if err := json.Unmarshal(b, &l); err != nil {
		return nil, fmt.Errorf("layout: %w", err)
	}
	l.Root = root
	th := map[string]Threshold{}
	if thresholdsPath != "" {
		if th, err = loadThresholds(thresholdsPath); err != nil {
			return nil, err
		}
	}
	base, err := template.New("base.gohtml").Funcs(templateFuncs()).
		ParseFiles(filepath.Join(tplDir, "base.gohtml"))
	if err != nil {
		return nil, err
	}
	t, err := base.Clone()
	if err != nil {
		return nil, err
	}
	if t, err = t.ParseFiles(filepath.Join(tplDir, "scrutin.gohtml")); err != nil {
		return nil, err
	}
	tc, err := base.Clone()
	if err != nil {
		return nil, err
	}
	if tc, err = tc.ParseFiles(filepath.Join(tplDir, "commune.gohtml")); err != nil {
		return nil, err
	}
	page := func(file string) (*template.Template, error) {
		c, err := base.Clone()
		if err != nil {
			return nil, err
		}
		return c.ParseFiles(filepath.Join(tplDir, file))
	}
	tco, err := page("company.gohtml")
	if err != nil {
		return nil, err
	}
	tsh, err := page("shareholder.gohtml")
	if err != nil {
		return nil, err
	}
	tof, err := page("officer.gohtml")
	if err != nil {
		return nil, err
	}
	tse, err := page("company-search.gohtml")
	if err != nil {
		return nil, err
	}
	return &Live{pool: pool, tpl: t, tplMunicipality: tc, tplCompany: tco, tplShareholder: tsh, tplOfficer: tof, tplSearch: tse, layout: l, thresholds: th}, nil
}

// ErrUnknownBallot means there is no ballot with that identifier.
var ErrUnknownBallot = errors.New("unknown ballot")

// ModelFromDB reads everything the page shows, except the roll call when
// withVotes is false. Independent reads run together: a page rendered on the
// fly pays for the longest one, not the sum.
func (lv *Live) ModelFromDB(ctx context.Context, slug string, withVotes bool) (ScrutinModel, []VoteLine, error) {
	var m ScrutinModel
	if lv.pool == nil {
		return m, nil, errors.New("no database configured")
	}
	var s Election
	err := scanElection(lv.pool.QueryRow(ctx, electionSelect+`WHERE slug = $1`, slug), &s)
	if errors.Is(err, pgx.ErrNoRows) {
		return m, nil, ErrUnknownBallot
	}
	if err != nil {
		return m, nil, err
	}
	s.complete(lv.thresholds)

	wanted := map[int64]bool{s.ID: true}
	var (
		groups     map[int64][]GroupLine
		votes      map[int64][]VoteLine
		prev, next *ElectionLink
	)
	g, gctx := errgroup.WithContext(ctx)
	if s.DossierID != nil {
		did := *s.DossierID
		g.Go(func() error {
			d, err := loadDossiersOnly(gctx, lv.pool, did)
			if err == nil {
				s.Dossier = d[did]
			}
			return err
		})
		g.Go(func() error {
			e, err := loadExposedOnly(gctx, lv.pool, did)
			if err == nil {
				s.Exposed = e[did]
			}
			return err
		})
	}
	g.Go(func() (err error) { groups, err = groupBreakdown(gctx, lv.pool, wanted); return })
	nVotes := 0
	if withVotes {
		g.Go(func() (err error) { votes, err = nominalVotes(gctx, lv.pool, wanted); return })
	} else {
		// Thin page: the roll call travels by another route, only its size is
		// needed ("570 recorded positions", seats without a position).
		g.Go(func() error {
			return lv.pool.QueryRow(gctx, `SELECT count(*) FROM mv.scrutin_vote_nominal WHERE scrutin_id = $1`, s.ID).Scan(&nVotes)
		})
	}
	// Same neighbours as the build: same institution, "date then number"
	// descending order; the previous ballot is the next one in that order.
	neighbour := func(op, order string) (*ElectionLink, error) {
		var sl, objet string
		err := lv.pool.QueryRow(gctx, `
			SELECT slug, objet FROM core.scrutin
			WHERE institution::text = $1
			  AND (date_seance, numero) `+op+` (SELECT date_seance, numero FROM core.scrutin WHERE id = $2)
			ORDER BY date_seance `+order+`, numero `+order+` LIMIT 1`, s.Institution, s.ID).Scan(&sl, &objet)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		t, _ := TitleShort(objet)
		return &ElectionLink{sl, t}, nil
	}
	g.Go(func() (err error) { prev, err = neighbour("<", "DESC"); return })
	g.Go(func() (err error) { next, err = neighbour(">", "ASC"); return })
	if err := g.Wait(); err != nil {
		return m, nil, err
	}

	if withVotes {
		nVotes = len(votes[s.ID])
	}
	gs := groups[s.ID]
	maxG := finishElection(&s, gs, nVotes)
	m = ScrutinModel{S: s, Groups: gs, NVotes: nVotes, MaxGroup: maxG,
		Previous: prev, Next: next, Src: ballotSource(lv.layout.Sources)}
	return m, votes[s.ID], nil
}

// Render writes the page. thin: the roll call is not in the HTML, a script
// reads it from dataSrc (and peopleSrc); see web/assets/site.js.
func (lv *Live) Render(m ScrutinModel, votes []VoteLine, thin bool, dataSrc, peopleSrc string) ([]byte, error) {
	d := scrutinData{Layout: layoutBallot(lv.layout, m.S), ScrutinModel: m, Votes: votes,
		Thin: thin, DataSrc: dataSrc, PeopleSrc: peopleSrc}
	var buf bytes.Buffer
	if err := lv.tpl.ExecuteTemplate(&buf, "base", d); err != nil {
		return nil, err
	}
	// What rewriteCanonical does afterwards to every file of the static build:
	// the token becomes the actual address of the page.
	html := bytes.ReplaceAll(shareRepeatedPaths(fixTypography(buf.Bytes())), []byte(placeholderCanonical),
		[]byte(lv.layout.CanonicalBase+"/scrutin/"+m.S.Slug+"/"))
	return html, nil
}

// Layout returns the footer and the resource names, so that the server
// publishes the same CSS and JS as the build.
func (lv *Live) Layout() Layout { return lv.layout }
