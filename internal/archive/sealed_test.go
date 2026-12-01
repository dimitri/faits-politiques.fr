package archive

import (
	"os"
	"path/filepath"
	"testing"
)

// Les contrôles de forme écartent ce que des serveurs ont réellement rendu à la
// place d'un document : une page, un PDF coupé, un corps vide.
func TestUsableFiles(t *testing.T) {
	write := func(content string) string {
		p := filepath.Join(t.TempDir(), "doc")
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	page := write("<!DOCTYPE html><title>Requête non autorisée</title>")
	pdf := write("%PDF-1.7\n1 0 obj\n%%EOF\n")
	cut := write("%PDF-1.7\n1 0 obj\n")
	sevenZ := write("7z\xbc\xaf\x27\x1c\x00\x04")
	empty := write("")

	if !IsPDF(pdf) || IsPDF(cut) || IsPDF(page) || IsPDF(empty) {
		t.Error("IsPDF : seul le PDF entier doit passer")
	}
	if !Is7z(sevenZ) || Is7z(page) || Is7z(empty) {
		t.Error("Is7z : seule l'archive doit passer")
	}
	if !NonEmptyFile(page) || NonEmptyFile(empty) || NonEmptyFile(empty+"absent") {
		t.Error("NonEmptyFile : un fichier absent ou vide ne passe pas")
	}
}
