package communes

import "testing"

// Les bornes suivent les en-têtes, pas un numéro de colonne, et une colonne sans
// code dans la nomenclature arrête le chargement.
func TestCompetencyColumns(t *testing.T) {
	index := map[string]string{"Eclairage public": "C1", "Autres": "C2"}
	headers := map[int]string{
		1: headerBeforeCompetencies, 2: "Eclairage public", 3: "Autres", 4: headerAfterCompetencies,
	}
	first, last, err := competencyColumns(headers, index)
	if err != nil || first != 2 || last != 3 {
		t.Fatalf("bornes %d-%d, erreur %v ; attendu 2-3", first, last, err)
	}
	headers[3] = "Colonne inconnue"
	if _, _, err := competencyColumns(headers, index); err == nil {
		t.Error("une colonne hors nomenclature doit être refusée")
	}
	if _, _, err := competencyColumns(map[int]string{1: "Autres"}, index); err == nil {
		t.Error("des bornes absentes doivent être refusées")
	}
}
