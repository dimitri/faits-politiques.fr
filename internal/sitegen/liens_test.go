package sitegen

import "testing"

// Les liens écrits depuis la racine suivent le préfixe du site, une seule fois ;
// les liens externes et les ancres ne bougent pas.
func TestPrefixSiteLinks(t *testing.T) {
	body := `<a href="/depute/x/">X</a> <a href="/">accueil</a> <a href="/fp/scrutin/1/">s</a> ` +
		`<a href="//exemple.test/">e</a> <a href="https://exemple.test/">h</a> <a href="#a">a</a>`
	want := `<a href="/fp/depute/x/">X</a> <a href="/fp/">accueil</a> <a href="/fp/scrutin/1/">s</a> ` +
		`<a href="//exemple.test/">e</a> <a href="https://exemple.test/">h</a> <a href="#a">a</a>`
	if got := prefixSiteLinks(body, "/fp"); got != want {
		t.Errorf("obtenu  %s\nattendu %s", got, want)
	}
	if got := prefixSiteLinks(body, ""); got != body {
		t.Errorf("sans préfixe, rien ne change : %s", got)
	}
}
