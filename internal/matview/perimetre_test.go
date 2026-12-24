package matview

import (
	"slices"
	"testing"
)

// A materialized view read only by the export.* views stays out of the CI dump.
func TestPerimetreExcludesOutsideCI(t *testing.T) {
	per := Perimetre()
	if slices.Contains(per, "mv.commune_median_taille") {
		t.Error("mv.commune_median_taille must not be in the CI perimeter")
	}
	for _, def := range Catalogue {
		if def.OutsideCI {
			continue
		}
		if !slices.Contains(per, def.QualifieNom()) {
			t.Errorf("%s is missing from the CI perimeter", def.QualifieNom())
		}
	}
}
