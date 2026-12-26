// fpserve is the Go server of the site, and its static counterpart.
//
//	fpserve serve   serves the site: main pages as static files, secondary pages
//	                (ballots, municipalities, companies, shareholders) rendered on
//	                the fly or served as files
//	fpserve build   writes the secondary pages as static files, from the same
//	                JSON and the same code, with no server
//
// Both options coexist at runtime: -secondary=auto serves the static file when
// it exists and renders on the fly only what is missing
// (docs/publication-dynamique-conception.md, section 10).
//
//   - Main pages are static: the server only relays them, from a directory
//     (-static) or from an S3-compatible object store (-origin), through an
//     in-memory LRU cache.
//   - Secondary pages (/scrutin/<id>/, /collectivites/commune/<code>/,
//     /societe/<siren>/, /actionnaire/<slug>/) are rendered on the fly with the
//     SAME template as the static build (internal/sitegen/live.go) and serve the
//     same CSS and JS files. Their data comes, depending on -secondary, from
//     the JSON objects of the object store (s3ssr), from the export.* views of
//     the database (pgjson), from the database tables (pg, ballots only), or
//     from the store with the roll call written by the browser (s3, ballots only).
//
// To compare the modes on one server, each is also reachable under
// /x/<mode>/... (static, proxy, pg, pgthin, pgjson, s3, s3ssr). Every response
// carries a Server-Timing header that separates reading the data from rendering.
package main

import (
	"compress/gzip"
	"container/list"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/singleflight"

	"github.com/faits-politiques/faits-politiques/internal/sitegen"
)

// ---- LRU cache bounded in bytes ---------------------------------------------

type entry struct {
	key  string
	body []byte
	end  time.Time // zero: never expires
}

type lru struct {
	mu       sync.Mutex
	max, cur int64
	ll       *list.List
	m        map[string]*list.Element
	hits     atomic.Int64
	miss     atomic.Int64
}

func newLRU(max int64) *lru { return &lru{max: max, ll: list.New(), m: map[string]*list.Element{}} }

func (c *lru) get(k string) (*entry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.m[k]; ok {
		e := el.Value.(*entry)
		if !e.end.IsZero() && time.Now().After(e.end) {
			c.ll.Remove(el)
			delete(c.m, k)
			c.cur -= int64(len(e.body))
			c.miss.Add(1)
			return nil, false
		}
		c.ll.MoveToFront(el)
		c.hits.Add(1)
		return e, true
	}
	c.miss.Add(1)
	return nil, false
}

func (c *lru) put(e *entry) {
	if c.max <= 0 || int64(len(e.body)) > c.max/4 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.m[e.key]; ok {
		c.cur -= int64(len(el.Value.(*entry).body))
		c.ll.Remove(el)
	}
	c.m[e.key] = c.ll.PushFront(e)
	c.cur += int64(len(e.body))
	for c.cur > c.max {
		last := c.ll.Back()
		old := last.Value.(*entry)
		c.ll.Remove(last)
		delete(c.m, old.key)
		c.cur -= int64(len(old.body))
	}
}

// ---- server -----------------------------------------------------------------

type server struct {
	static    string // directory of the static site
	origin    string // object store of the site (proxy mode)
	dataURL   string // object store of the JSON
	secondary string
	primary   string
	live      *sitegen.Live
	http      *http.Client
	cache     *lru // origin bytes (proxy, JSON)
	pages     *lru // rendered pages
	pagesTTL  time.Duration
	dataTTL   time.Duration
	sf        singleflight.Group
	src       sitegen.Source // the JSON: object store (cached), directory or views
	root      string         // URL prefix of the site, "" when it is at the root
	companies companyIndex   // names, for the search of /societe/
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "build" {
		build(os.Args[2:])
		return
	}
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "serve" {
		args = args[1:]
	}
	serve(args)
}

func serve(args []string) {
	fl := flag.NewFlagSet("serve", flag.ExitOnError)
	listen := fl.String("listen", ":8080", "listen address")
	static := fl.String("static", "site", "directory of the static site (main pages, CSS, JS)")
	tpl := fl.String("templates", "web/templates", "templates directory")
	layout := fl.String("layout", "", "layout.json written by the site build (default: <json>/layout.json if -json is a directory, else <static>/layout.json)")
	dataDir := fl.String("data", "data", "directory of data/seuils.csv")
	dsn := fl.String("db", os.Getenv("DATABASE_URL"), "Postgres database (modes pg, pgthin, pgjson)")
	pool := fl.Int("pool", 8, "maximum database connections")
	origin := fl.String("origin", "", "URL of the object store of the static site (proxy mode), e.g. http://s3:8333/fp-site")
	jsonSrc := fl.String("json", "", "where the JSON objects are: object store URL (http://s3:8333/fp-data) or directory of an export")
	experiments := fl.Bool("experiments", false, "serve /x/<mode>/, /data/ and /stats (needed by the s3 and pgthin modes); never on a public server")
	root := fl.String("root", "", "URL prefix under which the site is mounted (staging under a path, e.g. /fp): "+
		"links of the rendered pages carry it, and requests may carry it too")
	secondary := fl.String("secondary", "auto", "mode of the secondary pages: "+
		"auto (static file if it exists, else rendered from the JSON), static, proxy, s3ssr (rendered from the JSON), "+
		"pgjson (rendered from the export.* views), s3 (roll call written by the browser), pg and pgthin (from the tables; ballots only)")
	primary := fl.String("primary", "static", "mode of the main pages: static or proxy")
	cacheMB := fl.Int("cache-mb", 256, "size of the LRU cache of origin bytes, in MB (0: no cache)")
	pagesMB := fl.Int("cache-pages-mb", 0, "size of the LRU cache of rendered pages, in MB (0: no cache)")
	ttl := fl.Duration("cache-pages-ttl", 10*time.Minute, "lifetime of a rendered page in the cache")
	dataTTL := fl.Duration("cache-data-ttl", 5*time.Minute, "lifetime of a JSON object in the cache (objects are rewritten by each export)")
	fl.Parse(args)

	s := &server{static: *static, origin: strings.TrimRight(*origin, "/"), dataURL: strings.TrimRight(*jsonSrc, "/"),
		secondary: *secondary, primary: *primary,
		http:  &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: 64, MaxIdleConns: 256}},
		cache: newLRU(int64(*cacheMB) << 20), pages: newLRU(int64(*pagesMB) << 20), pagesTTL: *ttl, dataTTL: *dataTTL}

	var pg *pgxpool.Pool
	if *dsn != "" {
		cfg, err := pgxpool.ParseConfig(*dsn)
		if err != nil {
			log.Fatal(err)
		}
		cfg.MaxConns = int32(*pool)
		if pg, err = pgxpool.NewWithConfig(context.Background(), cfg); err != nil {
			log.Fatal(err)
		}
	}
	dir := ""
	switch {
	case s.dataURL == "":
	case strings.HasPrefix(s.dataURL, "http://") || strings.HasPrefix(s.dataURL, "https://"):
		s.src = timed{serverSource{s}}
	default:
		dir = s.dataURL
		s.src = timed{sitegen.DirSource{Root: s.dataURL}}
	}
	if *secondary == "pgjson" && pg != nil {
		// Straight from the views; what the database does not say (the dressing of
		// municipalities) comes from the JSON, when there are any.
		s.src = timed{sitegen.ViewSource{Pool: pg, Fallback: s.src}}
	}
	if *layout == "" {
		*layout = filepath.Join(*static, "layout.json")
		if dir != "" {
			*layout = filepath.Join(dir, "layout.json")
		}
	}
	*root = strings.TrimRight(*root, "/")
	s.root = *root
	lv, err := sitegen.NewLive(*tpl, *layout, filepath.Join(*dataDir, "seuils.csv"), *root, pg)
	if err != nil {
		log.Fatal(err)
	}
	s.live = lv

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok\n") })
	// Cache counters, raw JSON objects and forced rendering modes: for
	// measurements, never on a public server (the JSON carries the officers
	// without the noindex of their pages).
	if *experiments {
		mux.HandleFunc("/stats", s.stats)
		mux.HandleFunc("/data/", s.data)
		mux.HandleFunc("/x/", s.experiment)
	}
	for _, k := range kinds {
		mux.HandleFunc(k.prefix, func(w http.ResponseWriter, r *http.Request) { s.secondaryRoute(w, r, s.secondary, r.URL.Path) })
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if s.addSlash(w, r) {
			return
		}
		s.primaryPage(w, r, s.primary, r.URL.Path)
	})
	log.Printf("fpserve: %s, primary=%s secondary=%s static=%s", *listen, *primary, *secondary, *static)
	var h http.Handler = mux
	if *root != "" {
		// A reverse proxy may forward the path as received, prefix included;
		// paths without it (/healthz, a proxy that strips) are served as they are.
		h = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if rest, ok := strings.CutPrefix(r.URL.Path, *root+"/"); ok {
				r2 := r.Clone(r.Context())
				r2.URL.Path = "/" + rest
				r2.URL.RawPath = ""
				r = r2
			}
			mux.ServeHTTP(w, r)
		})
	}
	log.Fatal((&http.Server{Addr: *listen, Handler: compress(h), ReadHeaderTimeout: 5 * time.Second}).ListenAndServe())
}

func (s *server) stats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]any{
		"origin_cache": map[string]any{"hits": s.cache.hits.Load(), "miss": s.cache.miss.Load(), "bytes": s.cache.cur},
		"pages_cache":  map[string]any{"hits": s.pages.hits.Load(), "miss": s.pages.miss.Load(), "bytes": s.pages.cur},
	})
}

// /x/<mode>/<path>: any mode for any page.
func (s *server) experiment(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/x/")
	mode, p, ok := strings.Cut(rest, "/")
	if !ok {
		http.NotFound(w, r)
		return
	}
	p = "/" + p
	for _, k := range kinds {
		if strings.HasPrefix(p, k.prefix) {
			s.secondaryRoute(w, r, mode, p)
			return
		}
	}
	s.primaryPage(w, r, mode, p)
}

// ---- main pages: relay ------------------------------------------------------

func fileKey(p string) string {
	p = path.Clean("/" + p)
	if strings.HasSuffix(p, "/") || path.Ext(p) == "" {
		p = strings.TrimSuffix(p, "/") + "/index.html"
	}
	return strings.TrimPrefix(p, "/")
}

func staticHeaders(w http.ResponseWriter, key string) {
	if strings.HasSuffix(key, ".css") || strings.HasSuffix(key, ".js") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
	}
	if t := mime.TypeByExtension(path.Ext(key)); t != "" {
		w.Header().Set("Content-Type", t)
	}
}

func (s *server) primaryPage(w http.ResponseWriter, r *http.Request, mode, p string) {
	key := fileKey(p)
	switch mode {
	case "static":
		f, err := os.Open(filepath.Join(s.static, filepath.FromSlash(key)))
		if err != nil {
			s.notFound(w)
			return
		}
		defer f.Close()
		st, _ := f.Stat()
		staticHeaders(w, key)
		w.Header().Set("X-FP-Mode", "static")
		http.ServeContent(w, r, key, st.ModTime(), f)
	case "proxy":
		if s.origin == "" {
			http.Error(w, "no origin configured", http.StatusServiceUnavailable)
			return
		}
		t0 := time.Now()
		e, err := s.fetch(r.Context(), s.origin+"/"+key, 0)
		if err != nil {
			s.notFound(w)
			return
		}
		staticHeaders(w, key)
		w.Header().Set("X-FP-Mode", "proxy")
		w.Header().Set("Server-Timing", fmt.Sprintf("fetch;dur=%.2f", ms(time.Since(t0))))
		w.Write(e.body)
	default:
		http.NotFound(w, r)
	}
}

func (s *server) notFound(w http.ResponseWriter) {
	b, err := os.ReadFile(filepath.Join(s.static, "404.html"))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	if err == nil {
		w.Write(b)
	}
}

// fetch reads a URL of the object store through the LRU cache. Simultaneous
// reads of the same URL make a single one (singleflight). A positive ttl makes
// the entry expire.
func (s *server) fetch(ctx context.Context, url string, ttl time.Duration) (*entry, error) {
	if e, ok := s.cache.get(url); ok {
		return e, nil
	}
	v, err, _ := s.sf.Do(url, func() (any, error) {
		req, _ := http.NewRequestWithContext(context.WithoutCancel(ctx), http.MethodGet, url, nil)
		resp, err := s.http.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden {
			io.Copy(io.Discard, resp.Body)
			return nil, sitegen.ErrNotFound
		}
		if resp.StatusCode != http.StatusOK {
			io.Copy(io.Discard, resp.Body)
			return nil, fmt.Errorf("%s: %s", url, resp.Status)
		}
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}
		e := &entry{key: url, body: b}
		if ttl > 0 {
			e.end = time.Now().Add(ttl)
		}
		s.cache.put(e)
		return e, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(*entry), nil
}

// /data/<key>: the JSON objects, relayed (the browser reads them in mode s3).
// Objects are rewritten by each export: short browser cache.
func (s *server) data(w http.ResponseWriter, r *http.Request) {
	if s.src == nil {
		http.NotFound(w, r)
		return
	}
	key := strings.TrimPrefix(r.URL.Path, "/data/")
	if strings.Contains(key, "..") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	t0 := time.Now()
	b, err := s.src.Read(r.Context(), key)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Server-Timing", fmt.Sprintf("fetch;dur=%.2f", ms(time.Since(t0))))
	w.Write(b)
}

// serverSource reads the JSON of the object store through the server's LRU
// cache and singleflight; entries expire after -cache-data-ttl.
type serverSource struct{ s *server }

func (l serverSource) Read(ctx context.Context, key string) ([]byte, error) {
	e, err := l.s.fetch(ctx, l.s.dataURL+"/"+key, l.s.dataTTL)
	if err != nil {
		return nil, err
	}
	return e.body, nil
}

type timerKey struct{}

// timed adds the time spent reading the data to the request's timer, so that
// Server-Timing separates "data" from "render".
type timed struct{ sitegen.Source }

func (c timed) Read(ctx context.Context, key string) ([]byte, error) {
	t0 := time.Now()
	b, err := c.Source.Read(ctx, key)
	if t, ok := ctx.Value(timerKey{}).(*atomic.Int64); ok {
		t.Add(int64(time.Since(t0)))
	}
	return b, err
}

// ---- secondary pages --------------------------------------------------------

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// staticExists tells whether the page's file is in the static site.
func (s *server) staticExists(p string) bool {
	st, err := os.Stat(filepath.Join(s.static, filepath.FromSlash(fileKey(p))))
	return err == nil && !st.IsDir()
}

// kind is a family of secondary pages: its public prefix and how a page is
// rendered from the JSON objects.
type kind struct {
	name   string // for logs and cache keys
	prefix string // /scrutin/
	render func(ctx context.Context, lv *sitegen.Live, src sitegen.Source, id string) ([]byte, error)
}

var kinds = []kind{
	{"ballot", "/scrutin/", func(ctx context.Context, lv *sitegen.Live, src sitegen.Source, id string) ([]byte, error) {
		return lv.BallotSSR(ctx, src, id)
	}},
	{"municipality", "/collectivites/commune/", func(ctx context.Context, lv *sitegen.Live, src sitegen.Source, id string) ([]byte, error) {
		return lv.MunicipalitySSR(ctx, src, id)
	}},
	{"company", "/societe/", func(ctx context.Context, lv *sitegen.Live, src sitegen.Source, id string) ([]byte, error) {
		return lv.CompanySSR(ctx, src, id)
	}},
	{"officer", "/dirigeant/", func(ctx context.Context, lv *sitegen.Live, src sitegen.Source, id string) ([]byte, error) {
		return lv.OfficerSSR(ctx, src, id)
	}},
	{"shareholder", "/actionnaire/", func(ctx context.Context, lv *sitegen.Live, src sitegen.Source, id string) ([]byte, error) {
		return lv.ShareholderSSR(ctx, src, id)
	}},
}

func (s *server) secondaryRoute(w http.ResponseWriter, r *http.Request, mode, p string) {
	for _, k := range kinds {
		if !strings.HasPrefix(p, k.prefix) {
			continue
		}
		id := strings.Trim(strings.TrimPrefix(p, k.prefix), "/")
		// Companies, their officers and shareholders are not for search
		// engines: the officers are natural persons.
		if k.name == "company" || k.name == "officer" || k.name == "shareholder" {
			w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		}
		if id == "" && k.name == "company" {
			s.companySearch(w, r)
			return
		}
		if id == "" || strings.Contains(id, "/") {
			s.primaryPage(w, r, "static", p) // the index page stays static
			return
		}
		if !strings.HasSuffix(p, "/") && path.Ext(p) == "" {
			s.redirectWithSlash(w, r, p)
			return
		}
		s.secondaryPage(w, r, mode, p, k, id)
		return
	}
	http.NotFound(w, r)
}

// addSlash redirects the address of a directory written without its final
// slash, as a static file server does: the page has one address.
func (s *server) addSlash(w http.ResponseWriter, r *http.Request) bool {
	p := r.URL.Path
	if strings.HasSuffix(p, "/") || path.Ext(p) != "" {
		return false
	}
	st, err := os.Stat(filepath.Join(s.static, filepath.FromSlash(path.Clean("/"+p))))
	if err != nil || !st.IsDir() {
		return false
	}
	s.redirectWithSlash(w, r, p)
	return true
}

func (s *server) redirectWithSlash(w http.ResponseWriter, r *http.Request, p string) {
	// path.Clean keeps a request like //host from naming another site.
	target := s.root + path.Clean("/"+p) + "/"
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, target, http.StatusPermanentRedirect)
}

// secondaryPage: the mode chooses where the page comes from.
//
//	static, proxy   the file, like a main page
//	auto            the static file if it exists, else rendered from the JSON
//	s3ssr, pgjson   complete rendering from the JSON objects / from the views
//	s3, pg, pgthin  comparison variants (ballots only); other kinds are then
//	                rendered as in s3ssr
func (s *server) secondaryPage(w http.ResponseWriter, r *http.Request, mode, p string, k kind, id string) {
	if mode == "auto" {
		if s.staticExists(p) {
			s.primaryPage(w, r, "static", p)
			return
		}
		mode = "s3ssr"
	}
	if mode == "static" || mode == "proxy" {
		s.primaryPage(w, r, mode, p)
		return
	}
	if k.name != "ballot" && mode != "s3ssr" && mode != "pgjson" {
		mode = "s3ssr"
	}
	cacheKey := mode + ":" + k.name + ":" + id
	if e, ok := s.pages.get(cacheKey); ok {
		w.Header().Set("X-FP-Mode", mode+" (cache)")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Server-Timing", "cache;dur=0")
		w.Write(e.body)
		return
	}
	var (
		body []byte
		err  error
	)
	timer := new(atomic.Int64)
	ctx := context.WithValue(r.Context(), timerKey{}, timer)
	t0 := time.Now()
	var tData time.Duration
	needSource := func() bool {
		if s.src == nil {
			err = errors.New("no JSON source: set -json")
			return false
		}
		return true
	}
	switch {
	case mode == "pg" || mode == "pgthin":
		m, votes, e := s.live.ModelFromDB(ctx, id, mode == "pg")
		tData = time.Since(t0)
		if e != nil {
			err = e
			break
		}
		if mode == "pg" {
			body, err = s.live.Render(m, votes, false, "", "")
			break
		}
		if !needSource() {
			break
		}
		body, err = s.live.BallotThin(ctx, s.src, id, "/data")
	case mode == "s3":
		if !needSource() {
			break
		}
		body, err = s.live.BallotThin(ctx, s.src, id, "/data")
		tData = time.Duration(timer.Load())
	case mode == "s3ssr" || mode == "pgjson":
		if !needSource() {
			break
		}
		body, err = k.render(ctx, s.live, s.src, id)
		tData = time.Duration(timer.Load())
	default:
		http.NotFound(w, r)
		return
	}
	switch {
	case errors.Is(err, sitegen.ErrUnknownBallot), errors.Is(err, sitegen.ErrUnknownMunicipality),
		errors.Is(err, sitegen.ErrUnknownCompany), errors.Is(err, sitegen.ErrUnknownShareholder),
		errors.Is(err, sitegen.ErrUnknownOfficer),
		errors.Is(err, sitegen.ErrNotFound):
		s.notFound(w)
		return
	case err != nil:
		log.Printf("%s %s (%s): %v", k.name, id, mode, err)
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	total := time.Since(t0)
	timing := []string{fmt.Sprintf("data;dur=%.2f", ms(tData)), fmt.Sprintf("render;dur=%.2f", ms(total-tData))}
	if s.pages.max > 0 {
		s.pages.put(&entry{key: cacheKey, body: body, end: time.Now().Add(s.pagesTTL)})
	}
	w.Header().Set("X-FP-Mode", mode)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
	w.Header().Set("Server-Timing", strings.Join(timing, ", "))
	w.Write(body)
}

// ---- compression ------------------------------------------------------------

var gzipPool = sync.Pool{New: func() any { w, _ := gzip.NewWriterLevel(io.Discard, 5); return w }}

type gzipResponse struct {
	http.ResponseWriter
	gz   *gzip.Writer
	zip  bool
	seen bool
}

func (g *gzipResponse) WriteHeader(code int) {
	if !g.seen {
		g.seen = true
		ct := g.Header().Get("Content-Type")
		if g.Header().Get("Content-Encoding") == "" && code == http.StatusOK &&
			(strings.HasPrefix(ct, "text/") || strings.HasPrefix(ct, "application/json") || strings.HasPrefix(ct, "application/javascript")) {
			g.zip = true
			g.Header().Del("Content-Length")
			g.Header().Set("Content-Encoding", "gzip")
			g.Header().Add("Vary", "Accept-Encoding")
			g.gz = gzipPool.Get().(*gzip.Writer)
			g.gz.Reset(g.ResponseWriter)
		}
	}
	g.ResponseWriter.WriteHeader(code)
}

func (g *gzipResponse) Write(b []byte) (int, error) {
	if !g.seen {
		g.WriteHeader(http.StatusOK)
	}
	if g.zip {
		return g.gz.Write(b)
	}
	return g.ResponseWriter.Write(b)
}

// compress gzips text responses when the client accepts it, as Caddy or the CDN
// in front of the server would. A client that sends no Accept-Encoding (latency
// measurements of the server alone) gets the raw bytes.
func compress(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			h.ServeHTTP(w, r)
			return
		}
		g := &gzipResponse{ResponseWriter: w}
		h.ServeHTTP(g, r)
		if g.zip {
			g.gz.Close()
			gzipPool.Put(g.gz)
		}
	})
}
