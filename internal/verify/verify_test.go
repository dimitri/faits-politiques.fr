package verify

import (
	"strings"
	"testing"

	"github.com/faits-politiques/faits-politiques/internal/ingest"
)

// Un contrôle qui exige des lignes (min > 0) dans une table que la chaîne par
// défaut ne charge pas doit déclarer sa source : sinon build-full, qui ne
// charge que cette chaîne, échoue sur une base vide. Arrivé le 15 décembre
// 2026 avec le contrôle des dépenses fiscales des entreprises (source « dette »).
func TestControleDepensesFiscalesHorsChaineParDefaut(t *testing.T) {
	const nom = "les dépenses fiscales des entreprises sont identifiées de 2018 à 2025"
	chain := ingest.ChaineParDefaut()
	if chain["dette"] {
		t.Skip("la source « dette » est entrée dans la chaîne par défaut : ce contrôle y tourne légitimement")
	}
	for _, c := range checks {
		if c.name != nom {
			continue
		}
		if inChain(c, chain) {
			t.Fatalf("%q tourne dans le scope par défaut alors que sa donnée n'y est pas chargée", nom)
		}
		if !strings.Contains(c.query, "depense_fiscale_retenue") || c.min != 8 {
			t.Fatalf("le contrôle a changé de nature (%q, min %d) : ce test est à revoir", c.query, c.min)
		}
		return
	}
	t.Fatalf("contrôle %q introuvable", nom)
}
