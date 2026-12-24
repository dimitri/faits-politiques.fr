package sitegen

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func sampleBallots() ([]Election, map[int64][]VoteLine) {
	all := []Election{
		{ID: 1, Slug: "an-15-1", Institution: "ASSEMBLEE_NATIONALE", Legislature: 15},
		{ID: 2, Slug: "an-17-1", Institution: "ASSEMBLEE_NATIONALE", Legislature: 17},
		{ID: 3, Slug: "senat-2026-1", Institution: "SENAT", EstSenate: true},
	}
	votes := map[int64][]VoteLine{
		1: {{Slug: "a", Name: "A, Anne", Group: "G1", Position: "FOR"}, {Slug: "b", Name: "B, Bob", Group: "G2", Position: "AGAINST", Adjusted: true}},
		2: {{Slug: "a", Name: "A, Anne", Group: "G1", Position: "ABSTAIN"}},
		3: {{Slug: "c", Name: "C, Cléo", Group: "", Position: "FOR"}},
	}
	return all, votes
}

// The revision of a partition depends only on its content: the same input gives
// the same address (a frozen partition is never sent again), and a single
// changed position gives another.
func TestPartitionRevision(t *testing.T) {
	all, votes := sampleBallots()
	read := func() map[string]string {
		out := t.TempDir()
		if _, err := exportThinBallots(out, all, votes); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(out, "data", "revisions.json"))
		if err != nil {
			t.Fatal(err)
		}
		m := map[string]string{}
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	a, b := read(), read()
	for k, v := range a {
		if b[k] != v {
			t.Errorf("partition %s : unstable revision (%s then %s)", k, v, b[k])
		}
	}
	if len(a) != 3 {
		t.Fatalf("expected 3 partitions (assembly 15, 17, senate), got %v", a)
	}

	votes[2][0].Position = "AGAINST"
	c := read()
	if c["ballots-assembly-17"] == a["ballots-assembly-17"] {
		t.Error("the revision of the 17th legislature did not change although a vote changed")
	}
	if c["ballots-assembly-15"] != a["ballots-assembly-15"] {
		t.Error("the frozen 15th legislature changed revision")
	}
}

// A position is one digit; an unknown position is 0, never a neighbouring one.
func TestCodesPosition(t *testing.T) {
	for pos, want := range map[string]int{"FOR": 1, "AGAINST": 2, "ABSTAIN": 3, "ABSENT": 4, "NON_VOTING": 5, "": 0, "AUTRE": 0} {
		if got := positionCode[pos]; got != want {
			t.Errorf("%q : %d, expected %d", pos, got, want)
		}
	}
}

// The server finds the partition of a ballot from its slug; it must agree with
// the export's (ballotPartition).
func TestPartitionOfSlug(t *testing.T) {
	all, _ := sampleBallots()
	for _, s := range all {
		if got, want := PartitionOfSlug(s.Slug), ballotPartition(s); got != want {
			t.Errorf("%s : %q, export says %q", s.Slug, got, want)
		}
	}
	for slug, want := range map[string]string{"pe-201319": "ballots-ep", "an-16-3431": "ballots-assembly-16", "": "", "x-1": ""} {
		if got := PartitionOfSlug(slug); got != want {
			t.Errorf("%q : %q, expected %q", slug, got, want)
		}
	}
}

// Exporting then reading back gives the lines of the roll call: same order, same
// labels. That is what makes the page rendered from the JSON identical to the
// one the build writes from the database.
func TestVotesFromJSON(t *testing.T) {
	all, votes := sampleBallots()
	out := t.TempDir()
	if _, err := exportThinBallots(out, all, votes); err != nil {
		t.Fatal(err)
	}
	rev := map[string]string{}
	b, _ := os.ReadFile(filepath.Join(out, "data", "revisions.json"))
	if err := json.Unmarshal(b, &rev); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(out, "data", "ballots-assembly-15", rev["ballots-assembly-15"])
	pj, _ := os.ReadFile(filepath.Join(dir, "people.json"))
	vj, _ := os.ReadFile(filepath.Join(dir, "an-15-1.json"))
	pers, err := DecodePeople(pj)
	if err != nil {
		t.Fatal(err)
	}
	got, err := VotesFromJSON(vj, pers)
	if err != nil {
		t.Fatal(err)
	}
	want := votes[1]
	if len(got) != len(want) {
		t.Fatalf("%d lines, expected %d", len(got), len(want))
	}
	for i := range want {
		w := want[i]
		w.PositionFr = positionFr[w.Position]
		if got[i] != w {
			t.Errorf("line %d : %+v, expected %+v", i, got[i], w)
		}
	}
	if _, err := VotesFromJSON([]byte(`{"g":["A"],"p":[[9,0,1,0]]}`), pers); err == nil {
		t.Error("a line outside the dictionary must be refused")
	}
}
