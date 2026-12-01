package sitegen

import (
	"strings"
	"testing"
)

// Un mandat sorti du répertoire des élus ne s'affiche ni comme terminé à une
// date, ni comme libellé courant de la personne.
func TestUnpublishedEnd(t *testing.T) {
	got := periodUnpublishedEnd("2020-10-01", "2026-11-20")
	for _, want := range []string{"depuis le 01/10/2020", "fin non publiée", "au 20/11/2026"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q : « %s » attendu", got, want)
		}
	}
	if strings.Contains(got, "du 01/10/2020 au") {
		t.Errorf("%q présente la borne comme une fin", got)
	}
	gone := Term{Type: "SENATEUR", EndUnpublished: true}
	held := Term{Type: "CONSEILLER_REGIONAL"}
	if m, ok := currentTerm([]Term{gone, held}); !ok || m.Type != held.Type {
		t.Errorf("libellé tiré de %q", m.Type)
	}
	if m, ok := currentTerm([]Term{gone}); !ok || m.Type != gone.Type {
		t.Errorf("faute de mieux : %q", m.Type)
	}
	if _, ok := currentTerm(nil); ok {
		t.Error("aucun mandat, aucun libellé")
	}
}
