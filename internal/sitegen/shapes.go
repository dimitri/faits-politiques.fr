package sitegen

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"regexp"
	"strconv"
)

// A page with maps writes the same shapes many times: the rivers under every
// map, the département outlines of each choropleth, the overseas tiles.
// shareRepeatedPaths writes each repeated shape once, in a hidden <defs> at the
// top of the page, and turns every occurrence into a <use> of it. The page
// stays self-contained and needs no script.
//
// Ids are derived from the path data, so that a fragment taken from a written
// page into another one (see dataOfPage) can never point at a different shape.
// Such a fragment must bring sharedShapesOf the page along.
//
// The <use> keeps the attributes and children of the <path> it replaces (class,
// fill, data attributes, <title>), and the shared shape carries none, so it
// inherits its look from the <use>. A stylesheet selector does not reach inside
// a <use>: rules that target `path` in web/assets/style.css must also target
// `use.shape-ref`, which shapes_test.go checks.

// shapeRefClass marks the <use> elements standing for a <path>.
const shapeRefClass = "shape-ref"

// A shared shape costs a definition and one <use> per occurrence, on top of the
// path data itself; these are their approximate sizes in bytes.
const (
	definitionCost = 70
	useCost        = 30
)

func worthSharing(d string, occurrences int) bool {
	return len(d)*(occurrences-1) > definitionCost+useCost*occurrences
}

var (
	// Attribute values are quoted by the generators and by html/template, so
	// they never hold a raw '>'.
	shapeTagRe  = regexp.MustCompile(`<(/?)(path|defs|clipPath|symbol|marker|mask|pattern|script)\b([^>]*?)(/?)>`)
	pathDataRe  = regexp.MustCompile(`\sd="([^"]*)"`)
	idAttrRe    = regexp.MustCompile(`\sid="([^"]*)"`)
	classAttrRe = regexp.MustCompile(`\sclass="([^"]*)"`)
	bareShapeRe = regexp.MustCompile(`^(\s+vector-effect="inherit")?\s+id="[^"]*"\s+d="[^"]*"(\s+vector-effect="inherit")?\s*$`)
	bodyOpenRe  = regexp.MustCompile(`<body\b[^>]*>`)
	sharedRe    = regexp.MustCompile(`(?s)<svg class="shared-shapes"[^>]*><defs>.*?</defs></svg>`)
)

const sharedOpen = `<svg class="shared-shapes" width="0" height="0" aria-hidden="true" style="position:absolute"><defs>`

// sharedShapesOf returns the block of shared shapes of a written page, or nil.
func sharedShapesOf(page []byte) []byte { return sharedRe.Find(page) }

func shapeID(d string) string {
	h := fnv.New64a()
	h.Write([]byte(d))
	// 48 bits: short to repeat in every <use>, far from any collision.
	return "sh" + strconv.FormatUint(h.Sum64()>>16, 36)
}

type shapeTag struct {
	start, end           int
	closing, selfClosing bool
	name                 string
	attrs                []byte
}

func shareRepeatedPaths(page []byte) []byte {
	body := bodyOpenRe.FindIndex(page)
	if body == nil || bytes.Count(page, []byte("<path ")) < 2 {
		return page
	}

	var tags []shapeTag
	for _, m := range shapeTagRe.FindAllSubmatchIndex(page, -1) {
		tags = append(tags, shapeTag{start: m[0], end: m[1], closing: m[3] > m[2],
			name: string(page[m[4]:m[5]]), attrs: page[m[6]:m[7]], selfClosing: m[9] > m[8]})
	}

	// First pass: count the shapes drawn on the page, and note those already
	// defined once under an id (the outlines of the index thumbnails).
	count := map[string]int{}
	defined := map[string]string{} // path data → id of its bare definition
	definition := map[int]bool{}   // tags that are such a definition
	hidden := 0                    // depth inside <defs>, <clipPath>…
	for i, t := range tags {
		if t.name != "path" {
			if t.closing {
				hidden--
			} else if !t.selfClosing {
				hidden++
			}
			continue
		}
		if t.closing {
			continue
		}
		d := pathDataRe.FindSubmatch(t.attrs)
		if d == nil {
			continue
		}
		if hidden > 0 {
			if bareShapeRe.Match(t.attrs) {
				defined[string(d[1])] = string(idAttrRe.FindSubmatch(t.attrs)[1])
				definition[i] = true
			}
			continue
		}
		if !idAttrRe.Match(t.attrs) {
			count[string(d[1])]++
		}
	}

	// Second pass: rewrite.
	var out, defs bytes.Buffer
	ids := map[string]string{}
	used := map[string]bool{} // existing definitions now drawn through a <use>
	last := 0
	replaced := false // the last opening <path> became a <use>
	hidden = 0
	for _, t := range tags {
		if t.name != "path" {
			if t.closing {
				hidden--
			} else if !t.selfClosing {
				hidden++
			}
			continue
		}
		if t.closing {
			if replaced {
				out.Write(page[last:t.start])
				out.WriteString("</use>")
				last, replaced = t.end, false
			}
			continue
		}
		replaced = false
		if hidden > 0 || idAttrRe.Match(t.attrs) {
			continue
		}
		loc := pathDataRe.FindSubmatchIndex(t.attrs)
		if loc == nil {
			continue
		}
		d := string(t.attrs[loc[2]:loc[3]])
		id, existing := defined[d]
		if existing && len(d) <= useCost || !existing && !worthSharing(d, count[d]) {
			continue
		}
		if existing {
			used[id] = true
		} else if id = ids[d]; id == "" {
			id = shapeID(d)
			ids[d] = id
			// vector-effect is not inherited by default: take it from the <use>.
			fmt.Fprintf(&defs, `<path id="%s" d="%s" vector-effect="inherit"/>`, id, d)
		}

		attrs := append(append([]byte{}, t.attrs[:loc[0]]...), t.attrs[loc[1]:]...)
		if c := classAttrRe.FindSubmatchIndex(attrs); c != nil {
			attrs = append(attrs[:c[3]:c[3]], append([]byte(" "+shapeRefClass), attrs[c[3]:]...)...)
		} else {
			attrs = append([]byte(` class="`+shapeRefClass+`"`), attrs...)
		}
		out.Write(page[last:t.start])
		fmt.Fprintf(&out, `<use href="#%s"%s`, id, attrs)
		if t.selfClosing {
			out.WriteString("/>")
		} else {
			out.WriteString(">")
			replaced = true
		}
		last = t.end
	}
	if last == 0 {
		return page
	}
	out.Write(page[last:])

	res := out.Bytes()
	// An existing definition now drawn through a <use> must pass vector-effect
	// on too.
	for id := range used {
		open := []byte(`<path id="` + id + `" d="`)
		res = bytes.Replace(res, open, []byte(`<path vector-effect="inherit" id="`+id+`" d="`), 1)
	}
	if defs.Len() == 0 {
		return res
	}
	at := bodyOpenRe.FindIndex(res)[1]
	full := make([]byte, 0, len(res)+defs.Len()+128)
	full = append(full, res[:at]...)
	full = append(full, sharedOpen...)
	full = append(full, defs.Bytes()...)
	full = append(full, `</defs></svg>`...)
	return append(full, res[at:]...)
}
