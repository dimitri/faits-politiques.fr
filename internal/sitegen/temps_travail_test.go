package sitegen

import (
	"strings"
	"testing"
)

func TestDrawWorkingTime(t *testing.T) {
	w := workingTimeValues{
		"hours_worked_thousand":        {"FR": {2000: 40000, 2025: 45000}},
		"persons_employed_thousand":    {"FR": {2000: 25, 2025: 30}},
		"population_thousand":          {"FR": {2025: 68}},
		"productivity_hour_real_index": {"FR": {2000: 80, 2025: 100}},
	}
	got := drawWorkingTime(w, 2025)
	table := string(got["temps-travail-decomposition"])
	// 45000/30 hours per person employed, 45000/68 per inhabitant.
	for _, want := range []string{"1\u202f500", "662", "44,1 %", "—"} {
		if !strings.Contains(table, want) {
			t.Errorf("decomposition table lacks %q", want)
		}
	}
	if got["temps-travail-ocde"] != "" {
		t.Error("a figure without data must be left out")
	}
}
