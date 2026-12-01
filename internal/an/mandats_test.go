package an

import (
	"slices"
	"sort"
	"testing"
)

// Deux mandats ouverts le même jour : quel que soit l'ordre de lecture, le
// court passe d'abord et le long est borné à la veille du mandat suivant, qui
// n'est donc plus rejeté par la contrainte de non-chevauchement.
func TestMandateOrder(t *testing.T) {
	m := func(uid, debut, fin string) mandate {
		return mandate{UID: flexStr(uid), ActorRef: "PA1", BodyType: "ASSEMBLEE",
			DateDebut: flexStr(debut), DateFin: flexStr(fin)}
	}
	source := []mandate{
		m("PM696536", "2012-06-20", "2017-06-20"),
		m("PM723480", "2017-06-18", "2022-06-21"),
		m("PM645219", "2012-06-20", "2012-07-21"),
		m("PM386032", "2007-06-20", "2012-06-16"),
	}
	want := []string{"PM386032", "PM645219", "PM696536", "PM723480"}
	reversed := slices.Clone(source)
	slices.Reverse(reversed)
	for _, ms := range [][]mandate{source, reversed} {
		sort.Slice(ms, func(i, j int) bool { return mandateBefore(ms[i], ms[j]) })
		for i, uid := range want {
			if ms[i].UID.String() != uid {
				t.Fatalf("position %d : %s, attendu %s", i, ms[i].UID, uid)
			}
		}
		ends := patchOverlaps(ms, map[string]int64{"PA1": 1})
		if ends["PM696536"] != "2017-06-17" {
			t.Errorf("fin corrigée du mandat de 2012 : %q, attendu 2017-06-17", ends["PM696536"])
		}
	}
	open := []mandate{m("A", "2024-07-07", "2024-08-01"), m("B", "2024-07-07", "")}
	sort.Slice(open, func(i, j int) bool { return mandateBefore(open[i], open[j]) })
	if open[0].UID != "B" {
		t.Error("à même début, le mandat ouvert passe d'abord")
	}
}
