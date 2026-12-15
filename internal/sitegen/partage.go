package sitegen

// Pages partagées par leur seule adresse : un document de travail que rien ne
// lie depuis le site, absent du plan du site et marqué « noindex ». Le texte
// vit dans docs/partage/, hors de git (le dépôt est public) ; son adresse
// porte un jeton écrit dans le document (« <!-- jeton: … --> »).
//
// Ce n'est pas un secret : qui a l'adresse lit la page.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

const sharedDir = "docs/partage"

var reShareToken = regexp.MustCompile(`<!--\s*jeton:\s*([a-z0-9]{12,64})\s*-->`)

func buildShared(e *environment) error {
	if _, err := os.Stat(sharedDir); os.IsNotExist(err) {
		return nil
	}
	docs, err := loadDocs(sharedDir)
	if err != nil {
		return err
	}
	t := e.page("partage.gohtml")
	for _, d := range docs {
		m := reShareToken.FindStringSubmatch(string(d.Body))
		if m == nil {
			return fmt.Errorf("%s/%s : jeton absent (<!-- jeton: … -->, 12 caractères au moins)", sharedDir, d.File)
		}
		l := e.layout
		l.Title = d.Title
		l.NoIndex = true
		if err := e.writeSection("comprendre", t, filepath.Join(e.out, "partage", d.Slug+"-"+m[1], "index.html"), struct {
			Layout
			D *Doc
		}{l, d}); err != nil {
			return err
		}
	}
	return nil
}
