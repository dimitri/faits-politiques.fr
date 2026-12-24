package sitegen

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/faits-politiques/faits-politiques/internal/checksum"
	"github.com/faits-politiques/faits-politiques/internal/watermark"
)

// Every output node must be declared in the three places that tell what it
// depends on, or the build would never know when to redo it.
func TestExportNodesAreDeclared(t *testing.T) {
	for _, n := range exportNodes {
		if len(checksum.Sections[n.Node]) == 0 {
			t.Errorf("%s: no tables in internal/checksum.Sections", n.Node)
		}
		if len(exportFiles[n.Node]) == 0 {
			t.Errorf("%s: no files in exportFiles", n.Node)
		}
		if got := ResolveTargets([]string{n.Node}); len(got) != 1 || got[0] != n.Node {
			t.Errorf("%s: ResolveTargets = %v", n.Node, got)
		}
		found := false
		for _, k := range ExportKinds {
			found = found || k.Name == n.Family
		}
		if !found {
			t.Errorf("%s: unknown family %q", n.Node, n.Family)
		}
	}
	// Each family of ExportKinds has a node.
	for _, k := range ExportKinds {
		ok := false
		for _, n := range exportNodes {
			ok = ok || n.Family == k.Name
		}
		if !ok {
			t.Errorf("family %s has no output node", k.Name)
		}
	}
}

func TestOnlyExports(t *testing.T) {
	if !onlyExports([]string{"export-ballots", "export-companies"}) {
		t.Error("two output nodes should be recognised")
	}
	if onlyExports([]string{"export-ballots", "communes"}) || onlyExports(nil) {
		t.Error("a page section or an empty list is not an export-only request")
	}
}

func TestExportUnchanged(t *testing.T) {
	ctx := context.Background()
	sink := DirSink{Root: t.TempDir()}
	cur := exportState{DataHash: "d1", CodeHash: "c1"}

	if same, err := exportUnchanged(ctx, sink, cur, "export-x"); err != nil || same {
		t.Fatalf("no state recorded: unchanged = %v, err = %v", same, err)
	}
	b, _ := json.Marshal(cur)
	if _, err := sink.Put(ctx, exportStateKey("export-x"), b); err != nil {
		t.Fatal(err)
	}
	if same, _ := exportUnchanged(ctx, sink, cur, "export-x"); !same {
		t.Error("same fingerprints must be unchanged")
	}
	if same, _ := exportUnchanged(ctx, sink, exportState{DataHash: "d2", CodeHash: "c1"}, "export-x"); same {
		t.Error("changed data must not be unchanged")
	}
	if same, _ := exportUnchanged(ctx, sink, exportState{DataHash: "d1", CodeHash: "c2"}, "export-x"); same {
		t.Error("changed code must not be unchanged")
	}
	if same, _ := exportUnchanged(ctx, sink, exportState{CodeHash: "c1"}, "export-x"); same {
		t.Error("unknown data fingerprint must never be unchanged")
	}
	if same, _ := exportUnchanged(watermark.WithForce(ctx), sink, cur, "export-x"); same {
		t.Error("a forced run must not be skipped")
	}
}
