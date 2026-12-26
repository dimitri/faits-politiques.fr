package sitegen

// The output steps of the build that write the JSON objects of the pages
// rendered on the fly (fpserve), one node per family of entities. They sit in
// the same graph as the page nodes (buildRegistry), so `fpctl build` can request
// them by name and `fpctl list deps` shows them.
//
// What an export node depends on is declared in three places, all read by the
// same code that decides what a page section needs:
//
//   - the ingestion steps it needs to have run: ingestPrerequisites in
//     cmd/fpctl/build.go (the group "export");
//   - the tables whose content it reads, materialized views included:
//     internal/checksum.Sections, "export-<family>" (the fingerprint is
//     computed by the ingestion step "checksums");
//   - the files whose content decides what it writes: exportFiles below (the Go
//     code of the export and the SQL of the views).
//
// The node compares the two fingerprints with the ones recorded in the target
// itself (state/<node>.json, next to the objects) after the last successful
// export. Equal: nothing is read and nothing is sent. Different, or no state, or
// no fingerprint yet: every object is read from the views and sent, and the
// target skips the ones that are byte for byte identical.
//
// The target is the one of the build (-export-bucket or -export-dir). Without
// target the nodes do nothing, so that a full build of the site, which requests
// every node, keeps working where no object store is reachable (CI).

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/faits-politiques/faits-politiques/internal/logs"
	"github.com/faits-politiques/faits-politiques/internal/objectstore"
	"github.com/faits-politiques/faits-politiques/internal/pipeline"
	"github.com/faits-politiques/faits-politiques/internal/store"
	"github.com/faits-politiques/faits-politiques/internal/watermark"
	"github.com/jackc/pgx/v5/pgxpool"
)

// exportNode ties a node of the graph to a family of ExportKinds.
type exportNode struct{ Node, Family string }

// exportNodes lists the output nodes; the node name is also the key of its
// fingerprint (internal/checksum.Sections) and of its files (filesSection).
var exportNodes = []exportNode{
	{"export-ballots", "ballots"}, // also writes people.json, the dictionary of voters
	{"export-municipalities", "municipalities"},
	{"export-companies", "companies"},
	{"export-shareholders", "shareholders"},
	{"export-officers", "officers"},
}

// dressingNode names the state of the municipality dressing, written by the node
// "communes" of the site build with the fingerprints of the section "communes".
const dressingNode = "municipality-dressing"

// exportFiles: for each output node, the files whose content decides what it
// writes, the Go code of the export and the SQL of the views. Apart from
// filesSection (cache.go), which lists what the page sections need, assets and
// templates included: an export writes JSON only.
var exportFiles = map[string][]string{
	"export-ballots":        {"internal/sitegen/json_views.go", "internal/sitegen/export_nodes.go", "db/migrations/0217_json_views.sql"},
	"export-municipalities": {"internal/sitegen/json_views.go", "internal/sitegen/export_nodes.go", "db/migrations/0217_json_views.sql"},
	"export-companies":      {"internal/sitegen/json_views.go", "internal/sitegen/export_nodes.go", "db/migrations/0218_companies.sql", "db/migrations/0219_company_pages.sql"},
	"export-shareholders":   {"internal/sitegen/json_views.go", "internal/sitegen/export_nodes.go", "db/migrations/0218_companies.sql", "db/migrations/0219_company_pages.sql"},
	"export-officers":       {"internal/sitegen/json_views.go", "internal/sitegen/export_nodes.go", "db/migrations/0219_company_pages.sql"},
}

// IsExportNode says whether a section name is an output node.
func IsExportNode(name string) bool {
	for _, n := range exportNodes {
		if n.Node == name {
			return true
		}
	}
	return false
}

// Reader is implemented by the sinks that can give an object back: the state of
// an export is read from the target it was written to.
type Reader interface {
	Get(ctx context.Context, key string) (body []byte, found bool, err error)
}

// Get returns the file stored under key.
func (d DirSink) Get(_ context.Context, key string) ([]byte, bool, error) {
	b, err := os.ReadFile(filepath.Join(d.Root, filepath.FromSlash(key)))
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	return b, err == nil, err
}

// exportState is what the target remembers of the last successful export of a
// node: the fingerprint of the tables it read and the one of the code and SQL
// that produced the objects.
type exportState struct {
	DataHash string `json:"data_hash"`
	CodeHash string `json:"code_hash"`
}

func exportStateKey(node string) string { return "state/" + node + ".json" }

// currentExportState computes the fingerprints of node as of now.
func currentExportState(ctx context.Context, pool *pgxpool.Pool, node string) (exportState, error) {
	var cur exportState
	// No row yet (the step "checksums" has not run since the section exists):
	// the data are unknown, so the export is never skipped.
	_ = pool.QueryRow(ctx, `SELECT data_hash FROM core.section_checksum WHERE section = $1`, node).Scan(&cur.DataHash)
	var err error
	cur.CodeHash, err = hashFiles(exportFiles[node])
	return cur, err
}

// exportUnchanged tells whether the target already holds the export of the
// current data and code of node.
func exportUnchanged(ctx context.Context, sink Sink, cur exportState, node string) (bool, error) {
	if watermark.Forced(ctx) || cur.DataHash == "" {
		return false, nil
	}
	r, ok := sink.(Reader)
	if !ok {
		return false, nil
	}
	b, found, err := r.Get(ctx, exportStateKey(node))
	if err != nil || !found {
		return false, err
	}
	var prev exportState
	if json.Unmarshal(b, &prev) != nil {
		return false, nil
	}
	return prev == cur, nil
}

// runExportNode is the body of an output node.
func runExportNode(ctx context.Context, pool *pgxpool.Pool, n exportNode) (any, error) {
	sink := jsonExport.Sink
	if sink == nil {
		logs.Notice(n.Node + ": no export target (-export-bucket or -export-dir), skipped")
		return nil, nil
	}
	cur, err := currentExportState(ctx, pool, n.Node)
	if err != nil {
		return nil, err
	}
	unchanged, err := exportUnchanged(ctx, sink, cur, n.Node)
	if err != nil {
		return nil, err
	}
	if unchanged {
		logs.Notice(n.Node + ": tables and code unchanged since the last export, skipped")
		return nil, nil
	}
	err = ExportViews(ctx, pool, sink, ExportOptions{Jobs: jsonExport.Jobs, Kinds: map[string]bool{n.Family: true}},
		func(s string) { logs.Notice(s) })
	if err != nil {
		return nil, err
	}
	if cur.DataHash == "" {
		return nil, nil // nothing reliable to compare with next time
	}
	b, _ := json.Marshal(cur)
	if _, err := sink.Put(ctx, exportStateKey(n.Node), b); err != nil {
		return nil, fmt.Errorf("%s: recording the state: %w", n.Node, err)
	}
	return nil, nil
}

// registerExports declares the output nodes in region. Their data come from the
// database, not from another node: what they need is the ingestion, declared
// apart (see the head of this file).
func registerExports(region *pipeline.Registry, pool *pgxpool.Pool) {
	for _, n := range exportNodes {
		region.Add(pipeline.Step{
			Name: n.Node, Description: "writing the " + n.Family + " objects",
			Run: func(ctx context.Context, _ pipeline.Results) (any, error) { return runExportNode(ctx, pool, n) },
		})
	}
}

// runExports runs only output nodes: no template, no asset, no page, so no
// directory of site is produced. Called by RunSections when every requested
// section is an output node.
func runExports(ctx context.Context, sections []string) error {
	pool, err := store.OpenWithMaxConns(ctx, 4)
	if err != nil {
		return err
	}
	defer pool.Close()
	region := pipeline.NewRegistry(nil)
	registerExports(region, pool)
	_, err = region.Run(ctx, ResolveTargets(sections), pipeline.Options{Concurrency: 1})
	return err
}

// exportSink opens the target of the exports: a bucket, a directory, or none.
func exportSink(ctx context.Context, dir, bucket string) (Sink, error) {
	switch {
	case dir != "" && bucket != "":
		return nil, fmt.Errorf("-export-dir and -export-bucket are exclusive")
	case bucket != "":
		c, err := objectstore.Client(objectstore.FromEnv())
		if err != nil {
			return nil, err
		}
		if err := objectstore.EnsureBucket(ctx, c, bucket); err != nil {
			return nil, err
		}
		return objectstore.Writer{Client: c, Bucket: bucket}, nil
	case dir != "":
		return DirSink{Root: dir}, nil
	}
	return nil, nil
}

// onlyExports says whether every requested section is an output node.
func onlyExports(sections []string) bool {
	for _, s := range sections {
		if !IsExportNode(s) {
			return false
		}
	}
	return len(sections) > 0
}
