package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/faits-politiques/faits-politiques/internal/sitegen"
)

// build is "fpserve build": it writes as static files the secondary pages that
// "fpserve serve" would render on the fly (ballots, municipalities, companies,
// shareholders), from the same JSON, the same template and the same code. The
// output is laid over the site of the main pages:
//
//	fpctl build site -skip-secondary-pages -export-dir export -out site
//	fpctl build export -export-dir export
//	fpserve build -json export -out site
//
// No database, no server: a directory of JSON (or its object store) is enough.
func build(args []string) {
	fl := flag.NewFlagSet("build", flag.ExitOnError)
	jsonSrc := fl.String("json", "export", "where the JSON objects are: directory of an export, or object store URL")
	out := fl.String("out", "site", "site root to write (scrutin/..., collectivites/commune/..., societe/..., actionnaire/...)")
	layout := fl.String("layout", "", "layout.json written by the site build (default: <json>/layout.json, else <out>/layout.json)")
	tpl := fl.String("templates", "web/templates", "templates directory")
	thresholds := fl.String("thresholds", "data/seuils.csv", "data/seuils.csv")
	root := fl.String("root", "", "URL prefix of the site")
	jobs := fl.Int("jobs", runtime.NumCPU(), "pages rendered in parallel")
	kindsFlag := fl.String("kinds", "ballots,municipalities,companies,shareholders", "pages to write: any of ballots, municipalities, companies, shareholders, officers")
	only := fl.String("only", "", "comma-separated keys to write: ballot slugs, INSEE codes, SIRENs, shareholder slugs (default: all)")
	fl.Parse(args)

	if *layout == "" {
		*layout = filepath.Join(*jsonSrc, "layout.json")
		if _, err := os.Stat(*layout); err != nil {
			*layout = filepath.Join(*out, "layout.json")
		}
	}
	lv, err := sitegen.NewLive(*tpl, *layout, *thresholds, *root, nil)
	if err != nil {
		log.Fatal(err)
	}
	opt := sitegen.BuildOptions{Out: *out, Jobs: *jobs,
		Ballots: strings.Contains(*kindsFlag, "ballots"), Municipalities: strings.Contains(*kindsFlag, "municipalities"),
		Companies: strings.Contains(*kindsFlag, "companies"), Shareholders: strings.Contains(*kindsFlag, "shareholders"), Officers: strings.Contains(*kindsFlag, "officers"),
		Only: map[string]bool{}}
	for _, x := range strings.Split(*only, ",") {
		if x = strings.TrimSpace(x); x != "" {
			opt.Only[x] = true
		}
	}
	t0 := time.Now()
	n, err := lv.Build(context.Background(), sitegen.OpenSource(*jsonSrc), opt,
		func(s string) { fmt.Fprintln(os.Stderr, "  "+s) })
	if err != nil {
		log.Fatal(err)
	}
	fmt.Fprintf(os.Stderr, "fpserve build: %d pages written to %s in %s\n", n, *out, time.Since(t0).Round(time.Millisecond))
}
