package sitegen

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Rapprocher un candidat de sa fiche au répertoire national des élus.
//
// Les deux sources n'ont pas d'identifiant commun, et un homonyme unique n'est
// PAS une preuve : « Nathalie ARTHAUD » n'a qu'un homonyme au RNE, et c'est une
// conseillère municipale de Limey-Remenauville. Le rapprochement est donc écrit
// à la main, ligne à ligne, dans data/candidats-mandats-locaux.csv, avec sa
// vérification et sa source — les refus compris.
//
// La personne est désignée par son slug au RNE (nom et empreinte, déterministe),
// jamais par core.person.id : les id changent quand la table est reconstruite,
// et un id périmé affichait « 0 mandat » sur les fiches sans aucune erreur.
type TermLocal struct {
	Type, Role, Place, Depuis        string
	TypeCode, Municipality, District string
	Places                           []Place
}

type ReconciliationRNE struct {
	Status       string
	Verification string
	Source       string
	Terms        []TermLocal
}

func loadTermsPremises(ctx context.Context, pool *pgxpool.Pool, path string) (
	map[string]*ReconciliationRNE, error) {

	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]*ReconciliationRNE{}, nil
		}
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comment = '#'
	r.FieldsPerRecord = -1
	recs, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	out := map[string]*ReconciliationRNE{}
	var persons []string
	for i, rec := range recs {
		if i == 0 || len(rec) < 4 {
			continue
		}
		slug := strings.TrimSpace(rec[0])
		person := strings.TrimSpace(rec[1])
		rp := &ReconciliationRNE{
			Status: strings.TrimSpace(rec[2]), Verification: strings.TrimSpace(rec[3]),
		}
		if len(rec) > 4 {
			rp.Source = strings.TrimSpace(rec[4])
		}
		out[slug] = rp
		if rp.Status == "RETENU" {
			if person == "" {
				return nil, fmt.Errorf("%s : %s est RETENU sans slug de personne", path, slug)
			}
			persons = append(persons, person)
		}
	}
	if len(persons) == 0 {
		return out, nil
	}

	// Un rapprochement validé qui ne trouve plus personne doit arrêter la
	// construction : la fiche dirait « aucun mandat », ce qui serait faux.
	var missing []string
	if err := pool.QueryRow(ctx, `
		SELECT coalesce(array_agg(s ORDER BY s), '{}')
		FROM unnest($1::text[]) s
		WHERE NOT EXISTS (SELECT 1 FROM core.person p WHERE p.slug = s)`,
		persons).Scan(&missing); err != nil {
		return nil, err
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("%s : personne(s) introuvable(s) dans core.person : %s",
			path, strings.Join(missing, ", "))
	}

	// Une requête pour tous les id retenus, plutôt qu'une par ligne du CSV —
	// une vingtaine de rapprochements aujourd'hui, mais le même patron N+1
	// qu'ailleurs dans ce fichier.
	rows, err := pool.Query(ctx, `
		SELECT p.slug, m.mandate_type::text, coalesce(m.role,''),
		       coalesce(c.nom_clair, m.constituency, ''),
		       to_char(lower(m.validity),'DD/MM/YYYY'),
		       coalesce(m.commune_code,''), coalesce(m.constituency,'')
		FROM core.mandate m
		JOIN core.person p ON p.id = m.person_id
		LEFT JOIN ref.commune c ON c.code_insee=m.commune_code
		 AND c.cog_millesime=(SELECT max(cog_millesime) FROM ref.commune)
		WHERE p.slug = ANY($1) AND upper(m.validity) IS NULL
		ORDER BY p.slug, m.mandate_type`, persons)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	termsPerPerson := map[string][]TermLocal{}
	for rows.Next() {
		var person string
		var m TermLocal
		if err := rows.Scan(&person, &m.Type, &m.Role, &m.Place, &m.Depuis, &m.Municipality, &m.District); err != nil {
			return nil, err
		}
		m.TypeCode = m.Type
		m.Type = labelTerm(m.Type)
		termsPerPerson[person] = append(termsPerPerson[person], m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i, rec := range recs {
		if i == 0 || len(rec) < 4 {
			continue
		}
		slug := strings.TrimSpace(rec[0])
		if out[slug].Status == "RETENU" {
			out[slug].Terms = termsPerPerson[strings.TrimSpace(rec[1])]
		}
	}
	return out, nil
}

var labelsTerm = map[string]string{
	"MAIRE": "Maire", "CONSEILLER_MUNICIPAL": "Conseiller municipal",
	"CONSEILLER_COMMUNAUTAIRE": "Conseiller communautaire",
	"CONSEILLER_DEPARTEMENTAL": "Conseiller départemental",
	"CONSEILLER_REGIONAL":      "Conseiller régional",
	"DEPUTE":                   "Député", "SENATEUR": "Sénateur",
	"DEPUTE_EUROPEEN": "Député européen", "MINISTRE": "Ministre",
	"PRESIDENT_REPUBLIQUE": "Président de la République",
}

func labelTerm(t string) string {
	if l := labelsTerm[t]; l != "" {
		return l
	}
	return t
}

// locateTermsPremises pose la chaîne de lieux sur les mandats des candidats,
// une fois le résolveur construit.
func locateTermsPremises(premises map[string]*ReconciliationRNE, r *Resolver) {
	for _, rp := range premises {
		for i := range rp.Terms {
			m := &rp.Terms[i]
			m.Places = r.Term(m.TypeCode, m.Municipality, m.District)
		}
	}
}
