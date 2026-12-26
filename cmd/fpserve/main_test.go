package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/faits-politiques/faits-politiques/internal/sitegen"
)

func TestFileKey(t *testing.T) {
	for in, want := range map[string]string{
		"/":                    "index.html",
		"/scrutin/an-17-1/":    "scrutin/an-17-1/index.html",
		"/scrutin/an-17-1":     "scrutin/an-17-1/index.html",
		"/style.abc.css":       "style.abc.css",
		"/a/../../etc/passwd/": "etc/passwd/index.html", // never above the root
	} {
		if got := fileKey(in); got != want {
			t.Errorf("%q: %q, expected %q", in, got, want)
		}
	}
}

// The cache is bounded in bytes, evicts the least recently read, and refuses an
// object that alone would take more than a quarter of it.
func TestLRU(t *testing.T) {
	c := newLRU(100)
	put := func(k string, n int) { c.put(&entry{key: k, body: make([]byte, n)}) }
	put("a", 20)
	put("b", 20)
	put("c", 20)
	c.get("a") // a becomes the most recent
	put("d", 20)
	put("e", 20) // 100 bytes: full, not exceeded
	put("f", 20) // evicts b, the oldest
	if _, ok := c.get("b"); ok {
		t.Error("b should have been evicted")
	}
	if _, ok := c.get("a"); !ok {
		t.Error("a, recently read, was evicted")
	}
	put("gros", 40) // > max/4
	if _, ok := c.get("gros"); ok {
		t.Error("an object of more than a quarter of the cache must not enter it")
	}
	if c.cur > c.max {
		t.Errorf("cache beyond its bound : %d > %d", c.cur, c.max)
	}
}

func TestExpiry(t *testing.T) {
	c := newLRU(100)
	c.put(&entry{key: "x", body: []byte("1"), end: time.Now().Add(-time.Second)})
	if _, ok := c.get("x"); ok {
		t.Error("an expired entry is served")
	}
	if c.cur != 0 {
		t.Errorf("bytes counted after expiry : %d", c.cur)
	}
}

// -secondary=auto: the static file when it exists, else the page rendered from
// the JSON; a page in neither is a 404.
func TestSecondaryAuto(t *testing.T) {
	root := t.TempDir()
	static, data := filepath.Join(root, "site"), filepath.Join(root, "data")
	write := func(p, c string) {
		p = filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("site/scrutin/an-17-1/index.html", "STATIC")
	write("site/404.html", "MISSING")
	write("layout.json", `{"CSS":"style.x.css","JS":"site.x.js","CanonicalBase":"https://example.test"}`)
	write("data/municipality/01001.json", `{"code":"01001","name":"L'Abergement","population":800,"dept":"01","region":"84"}`)
	write("data/company/378901946.json", `{"siren":"378901946","name":"WORLDLINE","shareholders":[],"holdings":[],"accounts":[]}`)
	write("data/shareholder/bnp-paribas.json", `{"id":1,"slug":"bnp-paribas","name":"BNP Paribas","kind":"COMPANY","holdings":[]}`)

	lv, err := sitegen.NewLive("../../web/templates", filepath.Join(root, "layout.json"), "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	s := &server{static: static, dataURL: data, secondary: "auto", live: lv,
		src: timed{sitegen.DirSource{Root: data}}, pages: newLRU(0), cache: newLRU(0)}

	get := func(p string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		s.secondaryRoute(w, httptest.NewRequest("GET", p, nil), "auto", p)
		return w
	}
	if w := get("/scrutin/an-17-1/"); w.Code != 200 || w.Body.String() != "STATIC" {
		t.Errorf("static page: %d %q", w.Code, w.Body.String())
	}
	for p, want := range map[string]string{
		"/collectivites/commune/01001/": "Abergement",
		"/societe/378901946/":           "WORLDLINE",
		"/actionnaire/bnp-paribas/":     "BNP Paribas",
	} {
		w := get(p)
		if w.Code != 200 || w.Header().Get("X-FP-Mode") != "s3ssr" || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s rendered: %d %s %.80q", p, w.Code, w.Header().Get("X-FP-Mode"), w.Body.String())
		}
	}
	for _, p := range []string{"/collectivites/commune/99999/", "/scrutin/an-17-9/", "/societe/000000000/", "/actionnaire/inconnu/"} {
		if w := get(p); w.Code != 404 {
			t.Errorf("%s unknown: %d", p, w.Code)
		}
	}
}

func TestCompanySearchAndOfficers(t *testing.T) {
	root := t.TempDir()
	static, data := filepath.Join(root, "site"), filepath.Join(root, "data")
	write := func(p, c string) {
		p = filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("site/sujets/index.html", "STATIC")
	write("site/404.html", "MISSING")
	write("layout.json", `{"CSS":"style.x.css","JS":"site.x.js","CanonicalBase":"https://example.test"}`)
	write("data/search/companies.json", `[["378901946","WORLDLINE"]]`)
	write("data/officer/7.json", `{"id":7,"name":"Camille Exemple","offices":[{"siren":"378901946","name":"WORLDLINE","role":"65"}]}`)

	lv, err := sitegen.NewLive("../../web/templates", filepath.Join(root, "layout.json"), "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	s := &server{static: static, dataURL: data, secondary: "auto", live: lv, dataTTL: time.Minute, root: "/fp",
		src: timed{sitegen.DirSource{Root: data}}, pages: newLRU(0), cache: newLRU(0)}
	get := func(p string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", p, nil)
		s.secondaryRoute(w, r, "auto", r.URL.Path)
		return w
	}
	if w := get("/dirigeant/7/"); w.Code != 200 || !strings.Contains(w.Body.String(), "Camille Exemple") ||
		!strings.Contains(w.Header().Get("X-Robots-Tag"), "noindex") || !strings.Contains(w.Body.String(), `content="noindex`) {
		t.Errorf("officer page: %d %q", w.Code, w.Header().Get("X-Robots-Tag"))
	}
	if w := get("/societe/?q=world"); w.Code != 200 || !strings.Contains(w.Body.String(), "/societe/378901946/") {
		t.Errorf("search: %d", w.Code)
	}
	if w := get("/societe/?q=378+901+946"); w.Code != 303 || w.Header().Get("Location") != "/fp/societe/378901946/" {
		t.Errorf("search by SIREN: %d %q", w.Code, w.Header().Get("Location"))
	}
	if w := get("/dirigeant/7"); w.Code != 308 || w.Header().Get("Location") != "/fp/dirigeant/7/" {
		t.Errorf("missing slash: %d %q", w.Code, w.Header().Get("Location"))
	}
	w := httptest.NewRecorder()
	if !s.addSlash(w, httptest.NewRequest("GET", "/sujets?x=1", nil)) || w.Header().Get("Location") != "/fp/sujets/?x=1" {
		t.Errorf("directory: %d %q", w.Code, w.Header().Get("Location"))
	}
	if s.addSlash(httptest.NewRecorder(), httptest.NewRequest("GET", "/nothing", nil)) {
		t.Error("no redirect for a path that is not a directory")
	}
}
