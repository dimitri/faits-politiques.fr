package ingest

import (
	"testing"

	"github.com/faits-politiques/faits-politiques/internal/pipeline"
)

// Le pool doit laisser à chaque étape menée de front une seconde connexion,
// et à la copie intégrale du Journal officiel ses quatre flux : un pool égal à
// -j fige le chargement complet.
func TestConcurrenceDuPool(t *testing.T) {
	for _, c := range []struct {
		j    int
		want int32
	}{{0, 16}, {1, 16}, {4, 16}, {8, 20}, {32, 44}} {
		if got := concurrenceDuPool([]pipeline.Options{{Concurrency: c.j}}); got != c.want {
			t.Errorf("-j %d : %d connexions, attendu %d", c.j, got, c.want)
		}
	}
	if got := concurrenceDuPool(nil); got != 16 {
		t.Errorf("sans option : %d connexions, attendu 16", got)
	}
}
