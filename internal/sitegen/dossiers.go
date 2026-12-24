package sitegen

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TextLine struct {
	Kind, Title, DateDeposit string
	Authors                  []string
	Government               bool
}

type Initiator struct{ Name, Slug string }

type Dossier struct {
	Slug, Title      string
	URLAN, URLSenate string
	Texts            []TextLine
	Initiators       []Initiator
	Government       bool
	// Promulgation : la loi qui est sortie de ce dossier, par égalité EXACTE de
	// référence NOR entre le flux de l'Assemblée et le Journal officiel — voir
	// internal/an/promulgation.go. Nil si ce dossier n'a jamais été promulgué
	// (rejeté, retiré, encore en discussion).
	Promulgation *Promulgation
}

// Promulgation : ce qu'une loi devient au Journal officiel. TexteURL est
// renseigné seulement quand le texte a été retrouvé dans le corpus JORF
// chargé — voir la colonne jo_texte_id, nullable par construction.
type Promulgation struct {
	CodeLaw, DateJO, DatePromulgation, URLLegifrance string
	TextURL                                          string
}

var kindFr = map[string]string{
	"PROJET_DE_LOI":             "Projet de loi",
	"PROPOSITION_DE_LOI":        "Proposition de loi",
	"PROPOSITION_DE_RESOLUTION": "Proposition de résolution",
}

// loadDossiers charge, pour chaque scrutin qui en référence un, le dossier
// législatif et les textes qui le composent.
//
// L'open data de l'Assemblée ne publie pas nativement les exposés des motifs
// dans ce flux — ils viennent d'un point d'accès séparé (internal/an/exposes.go,
// core.texte_expose, chargé sur internal/sitegen/scrutins.go). Ce bloc-ci dit ce qui
// a été déposé, par qui, et — via Promulgation — ce qu'il est devenu au
// Journal officiel : trois faits, jamais un résumé du contenu rédigé ici.
func loadDossiers(ctx context.Context, pool *pgxpool.Pool) (map[int64]*Dossier, error) {
	return loadDossiersOnly(ctx, pool, 0)
}

// loadDossiersOnly loads a single file (only > 0), for the page rendered on
// the fly: reading the 6,000 files to show one would cost more than the
// rendering itself (live.go).
func loadDossiersOnly(ctx context.Context, pool *pgxpool.Pool, only int64) (map[int64]*Dossier, error) {
	dossiers := map[int64]*Dossier{} // indexé par core.dossier.id
	rows, err := pool.Query(ctx, `
		SELECT DISTINCT d.id, d.slug, d.titre,
		       coalesce(d.titre_chemin,''), coalesce(d.senat_chemin,'')
		FROM core.dossier d
		WHERE EXISTS (SELECT 1 FROM core.scrutin s WHERE s.dossier_id = d.id)
		  AND ($1::bigint = 0 OR d.id = $1)`, only)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		d := &Dossier{}
		var id int64
		var pathAN, pathSenate string
		if err := rows.Scan(&id, &d.Slug, &d.Title, &pathAN, &pathSenate); err != nil {
			return nil, err
		}
		if pathAN != "" {
			d.URLAN = "https://www.assemblee-nationale.fr/dyn/17/dossiers/" + pathAN
		}
		// senatChemin est tantôt un segment, tantôt une URL complète : la
		// source mélange les deux formes pour le même champ.
		switch {
		case strings.HasPrefix(pathSenate, "http"):
			d.URLSenate = pathSenate
		case pathSenate != "":
			d.URLSenate = "https://www.senat.fr/dossier-legislatif/" + pathSenate + ".html"
		}
		dossiers[id] = d
	}
	rows.Close()

	rows, err = pool.Query(ctx, `
		SELECT t.dossier_id, t.id, t.kind, t.titre,
		       coalesce(to_char(t.date_depot,'DD/MM/YYYY'),'')
		FROM core.texte t
		WHERE t.dossier_id = ANY($1)
		ORDER BY t.dossier_id, t.date_depot NULLS LAST, t.id`, keys(dossiers))
	if err != nil {
		return nil, err
	}
	// Position of a text in its file. A pointer to d.Texts[i] does not hold: the
	// next append moves the array, and the authors and the "government" flag set
	// afterwards on that pointer were lost (pages showed "see the initiative of
	// the file" for a government bill).
	type placeTexte struct {
		d *Dossier
		i int
	}
	textIdx := map[int64]placeTexte{}
	for rows.Next() {
		var did, tid int64
		var t TextLine
		if err := rows.Scan(&did, &tid, &t.Kind, &t.Title, &t.DateDeposit); err != nil {
			return nil, err
		}
		if d, ok := dossiers[did]; ok {
			if fr, ok := kindFr[t.Kind]; ok {
				t.Kind = fr
			}
			d.Texts = append(d.Texts, t)
			textIdx[tid] = placeTexte{d, len(d.Texts) - 1}
		}
	}
	rows.Close()

	// L'initiateur est publié au niveau du DOSSIER, pas du document : le champ
	// « auteurs » d'une proposition de loi ne contient que l'organe
	// « Assemblée nationale ». On lit donc la source là où elle met l'information.
	rows, err = pool.Query(ctx, `
		SELECT a.dossier_id, a.role,
		       coalesce(p.given_name || ' ' || p.family_name, o.name, ''),
		       coalesce(p.slug, '')
		FROM core.dossier_author a
		LEFT JOIN core.person p ON p.id = a.person_id
		LEFT JOIN core.organization o ON o.id = a.organization_id
		WHERE a.dossier_id = ANY($1)
		ORDER BY a.dossier_id, a.rang NULLS LAST, a.id`, keys(dossiers))
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var did int64
		var role, name, slug string
		if err := rows.Scan(&did, &role, &name, &slug); err != nil {
			return nil, err
		}
		d, ok := dossiers[did]
		if !ok || name == "" {
			continue
		}
		if role == "GOUVERNEMENT" {
			d.Government = true
			continue
		}
		if len(d.Initiators) < 12 {
			d.Initiators = append(d.Initiators, Initiator{Name: name, Slug: slug})
		}
	}
	rows.Close()

	// « Qui propose » est une dimension distincte de « qui vote » : c'est
	// l'origine politique documentée du texte, transcrite telle que publiée.
	rows, err = pool.Query(ctx, `
		SELECT a.texte_id, a.role,
		       coalesce(p.given_name || ' ' || p.family_name, o.name, '')
		FROM core.texte_author a
		LEFT JOIN core.person p ON p.id = a.person_id
		LEFT JOIN core.organization o ON o.id = a.organization_id
		WHERE a.texte_id = ANY($1)
		ORDER BY a.texte_id, a.rang NULLS LAST, a.id`, keysOf(textIdx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var tid int64
		var role, name string
		if err := rows.Scan(&tid, &role, &name); err != nil {
			return nil, err
		}
		pl, ok := textIdx[tid]
		if !ok || name == "" {
			continue
		}
		t := &pl.d.Texts[pl.i]
		if role == "GOUVERNEMENT" {
			t.Government = true
			continue
		}
		if len(t.Authors) < 8 {
			t.Authors = append(t.Authors, name)
		}
	}

	// La loi promulguée, quand ce dossier en a produit une — par égalité EXACTE
	// de référence NOR (core.dossier_promulgation), jamais un rapprochement de
	// titres. jo_texte_id peut être NULL : le dossier porte sa propre référence
	// même quand le texte promulgué n'est pas (encore) dans le corpus JORF chargé.
	prows, err := pool.Query(ctx, `
		SELECT dp.dossier_id, dp.code_loi,
		       coalesce(to_char(dp.date_jo,'DD/MM/YYYY'),''),
		       coalesce(to_char(dp.date_promulgation,'DD/MM/YYYY'),''),
		       dp.jo_texte_id
		FROM core.dossier_promulgation dp WHERE dp.dossier_id = ANY($1)`, keys(dossiers))
	if err != nil {
		return nil, err
	}
	defer prows.Close()
	for prows.Next() {
		var did int64
		var p Promulgation
		var joID *string
		if err := prows.Scan(&did, &p.CodeLaw, &p.DateJO, &p.DatePromulgation, &joID); err != nil {
			return nil, err
		}
		if joID != nil {
			p.TextURL = "https://www.legifrance.gouv.fr/jorf/id/" + *joID
		}
		if d, ok := dossiers[did]; ok {
			d.Promulgation = &p
		}
	}
	if err := prows.Err(); err != nil {
		return nil, err
	}
	return dossiers, nil
}

func keys(m map[int64]*Dossier) []int64 {
	out := make([]int64, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func keysOf[V any](m map[int64]V) []int64 {
	out := make([]int64, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
