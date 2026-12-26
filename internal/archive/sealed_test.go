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

func TestIsPage(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	for _, c := range []struct {
		name, body string
		want       bool
	}{
		{"page", "<html><head><title>IFI 2025</title></head></html>", true},
		{"body mentions maintenance", "<title>Budget</title><p>site en maintenance</p>", true},
		{"data", `{"total": 1}`, true},
		{"maintenance", "<html><head><title>Impôts.gouv.fr – site en maintenance</title></head></html>", false},
		{"empty", "", false},
	} {
		if got := IsPage(write(c.name, c.body)); got != c.want {
			t.Errorf("IsPage(%s) = %v, want %v", c.name, got, c.want)
		}
	}
	if IsPage(filepath.Join(dir, "absent")) {
		t.Error("IsPage: a missing file does not pass")
	}
}
