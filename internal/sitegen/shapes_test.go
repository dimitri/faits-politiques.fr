package sitegen

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestShareRepeatedPaths(t *testing.T) {
	river := "M 1 2 l " + strings.Repeat("3 4 ", 60) + "z"
	outline := "M 5 6 l " + strings.Repeat("7 8 ", 60) + "z"
	short := "M 0 0 l 1 1 z"
	page := `<html><body class="x">` +
		`<svg><defs><path id="d01" d="` + outline + `"/></defs></svg>` +
		`<svg class="geo"><path class="fleuve" d="` + river + `"/><path d="` + short + `"/></svg>` +
		`<svg class="geo"><path class="fleuve" d="` + river + `"/><path d="` + short + `"/>` +
		`<path data-code="01" d="` + outline + `" fill="#123"><title>Ain</title></path></svg>` +
		`<svg><path id="keep" d="` + river + `"/></svg>` +
		`</body></html>`
	got := string(shareRepeatedPaths([]byte(page)))

	id := shapeID(river)
	want := `<html><body class="x">` + sharedOpen +
		`<path id="` + id + `" d="` + river + `" vector-effect="inherit"/></defs></svg>` +
		`<svg><defs><path vector-effect="inherit" id="d01" d="` + outline + `"/></defs></svg>` +
		`<svg class="geo"><use href="#` + id + `" class="fleuve shape-ref"/><path d="` + short + `"/></svg>` +
		`<svg class="geo"><use href="#` + id + `" class="fleuve shape-ref"/><path d="` + short + `"/>` +
		`<use href="#d01" class="shape-ref" data-code="01" fill="#123"><title>Ain</title></use></svg>` +
		`<svg><path id="keep" d="` + river + `"/></svg>` +
		`</body></html>`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}

	small := "M 0 0 l " + strings.Repeat("1 1 ", 20) + "z"
	twice := `<html><body><svg><path d="` + small + `"/><path d="` + small + `"/></svg></body></html>`
	if got := string(shareRepeatedPaths([]byte(twice))); got != twice {
		t.Errorf("sharing a short shape would grow the page:\n%s", got)
	}

	once := `<html><body><svg><path d="` + river + `"/><path d="` + outline + `"/></svg></body></html>`
	if got := string(shareRepeatedPaths([]byte(once))); got != once {
		t.Errorf("a page without repetition changed:\n%s", got)
	}
}

// A topic page embeds the <main> of a page already written: the shared shapes
// must follow, and a second pass over the host page must reuse them.
func TestSharedShapesFollowEmbeddedPage(t *testing.T) {
	river := "M 1 2 l " + strings.Repeat("3 4 ", 60) + "z"
	maps := `<svg class="geo"><path class="fleuve" d="` + river + `"/></svg>` +
		`<svg class="geo"><path class="fleuve" d="` + river + `"/></svg>`
	out := t.TempDir()
	if err := os.MkdirAll(filepath.Join(out, "securite"), 0o755); err != nil {
		t.Fatal(err)
	}
	source := shareRepeatedPaths([]byte(`<html><body><main class="wrap" id="contenu">` + maps + `</main></body></html>`))
	if err := os.WriteFile(filepath.Join(out, "securite", "index.html"), source, 0o644); err != nil {
		t.Fatal(err)
	}

	host := string(shareRepeatedPaths([]byte(`<html><body>` + string(dataOfPage(out, "/securite/")) + maps + `</body></html>`)))
	id := shapeID(river)
	if n := strings.Count(host, ` id="`+id+`"`); n != 1 {
		t.Errorf("shape defined %d times, want 1:\n%s", n, host)
	}
	if n := strings.Count(host, `<use href="#`+id+`"`); n != 4 {
		t.Errorf("shape drawn %d times, want 4:\n%s", n, host)
	}
}

// A stylesheet rule that styles a <path> must style the <use> standing for it.
func TestStylesheetPathRulesCoverSharedShapes(t *testing.T) {
	css, err := os.ReadFile("../../web/assets/style.css")
	if err != nil {
		t.Fatal(err)
	}
	rules := regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(string(css), "")
	bare := regexp.MustCompile(`(^|[^\w.#(-])path($|[^\w-])`)
	for _, m := range regexp.MustCompile(`([^{};]+)\{`).FindAllStringSubmatch(rules, -1) {
		selector := strings.ReplaceAll(m[1], ":is(path,use:where(.shape-ref))", "")
		if bare.MatchString(selector) {
			t.Errorf("selector %q targets path only: write :is(path,use:where(.shape-ref))",
				strings.TrimSpace(m[1]))
		}
	}
}
