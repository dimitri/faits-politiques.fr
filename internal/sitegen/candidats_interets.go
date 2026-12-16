package sitegen

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Ce que les candidats ont déclaré à la HATVP, et ce que le Registre national
// des entreprises dit des sociétés où ils figurent. Les deux rapprochements
// sont éditoriaux : data/candidats-hatvp.csv et data/candidats-societes.csv.

// DeclarationCandidat : la dernière déclaration d'intérêts publiée d'un candidat.
type DeclarationCandidat struct {
	Depot  string // « 24 janvier 2025 »
	Autres int    // déclarations antérieures, publiées aussi
	Parts  []PartDeclaree
	Blocs  []BlocDeclaration
}

type PartDeclaree struct {
	Societe, Parts, Capital, Valeur, Commentaire string
}

type BlocDeclaration struct {
	Titre    string
	Elements []ElementDeclare
}

type ElementDeclare struct {
	Ou, Quoi, Periode, Commentaire string
	Revenus                        []string
	SansRevenu                     bool
}

// Elements : ce que la déclaration contient, participations comprises.
func (d *DeclarationCandidat) Elements() int {
	n := len(d.Parts)
	for _, b := range d.Blocs {
		n += len(b.Elements)
	}
	return n
}

// Les blocs affichés, dans l'ordre. L'activité du conjoint et les noms des
// collaborateurs parlementaires, publiés eux aussi par la HATVP, concernent
// d'autres personnes que le candidat : ils ne sont pas reproduits ici.
var blocsDeclaration = []struct{ bloc, titre string }{
	{"activProfCinqDerniereDto", "Activités professionnelles des cinq années précédentes"},
	{"activConsultantDto", "Activités de conseil"},
	{"participationDirigeantDto", "Fonctions dirigeantes dans des organismes ou des sociétés"},
	{"fonctionBenevoleDto", "Fonctions bénévoles"},
	{"mandatElectifDto", "Mandats électifs"},
}

type ligneDeclaration struct {
	bloc                                string
	element                             int
	description, employeur, commentaire string
	annee                               int
	montant                             *float64
	debut, fin, parts, capital, valeur  string
}

func loadDeclarationsCandidats(ctx context.Context, pool *pgxpool.Pool, path string) (map[string]*DeclarationCandidat, error) {
	recs, err := lireCSVCommente(path, 4)
	if err != nil {
		return nil, err
	}
	out := map[string]*DeclarationCandidat{}
	for _, rec := range recs {
		slug, nom, prenom := rec[0], rec[1], rec[2]
		naissance, err := time.Parse(time.DateOnly, rec[3])
		if err != nil {
			return nil, fmt.Errorf("%s : date de naissance de %s : %w", path, slug, err)
		}
		rows, err := pool.Query(ctx, `
			SELECT id, nom, prenom, date_depot FROM core.declaration
			 WHERE date_naissance = $1 AND type_declaration IN ('DI', 'DIA') AND date_depot IS NOT NULL
			 ORDER BY date_depot DESC`, naissance)
		if err != nil {
			return nil, err
		}
		var dernier int64
		var depot time.Time
		n := 0
		for rows.Next() {
			var id int64
			var dn, dp string
			var t time.Time
			if err := rows.Scan(&id, &dn, &dp, &t); err != nil {
				rows.Close()
				return nil, err
			}
			if !strings.EqualFold(dn, nom) || !strings.EqualFold(dp, prenom) {
				continue
			}
			if n == 0 {
				dernier, depot = id, t
			}
			n++
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
		if n == 0 {
			// La HATVP retire une déclaration quelque temps après la fin du
			// mandat : la fiche perd alors sa section, la construction continue.
			continue
		}
		lignes, err := lignesDeclaration(ctx, pool, dernier)
		if err != nil {
			return nil, err
		}
		d := assembleDeclaration(lignes)
		d.Depot, d.Autres = dateLongueFR(depot), n-1
		out[slug] = d
	}
	return out, nil
}

func lignesDeclaration(ctx context.Context, pool *pgxpool.Pool, id int64) ([]ligneDeclaration, error) {
	rows, err := pool.Query(ctx, `
		SELECT bloc, coalesce(element, rang), coalesce(description, ''), coalesce(employeur, ''),
		       coalesce(commentaire, ''), coalesce(annee, 0), montant::float8,
		       coalesce(date_debut, ''), coalesce(date_fin, ''), coalesce(parts, ''),
		       coalesce(capital_detenu, ''), coalesce(evaluation, '')
		  FROM core.declaration_item WHERE declaration_id = $1 ORDER BY bloc, rang`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ligneDeclaration
	for rows.Next() {
		var l ligneDeclaration
		if err := rows.Scan(&l.bloc, &l.element, &l.description, &l.employeur, &l.commentaire,
			&l.annee, &l.montant, &l.debut, &l.fin, &l.parts, &l.capital, &l.valeur); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func assembleDeclaration(lignes []ligneDeclaration) *DeclarationCandidat {
	type cle struct {
		bloc    string
		element int
	}
	groupes := map[cle][]ligneDeclaration{}
	var ordre []cle
	for _, l := range lignes {
		k := cle{l.bloc, l.element}
		if _, ok := groupes[k]; !ok {
			ordre = append(ordre, k)
		}
		groupes[k] = append(groupes[k], l)
	}
	d := &DeclarationCandidat{}
	parBloc := map[string][]ElementDeclare{}
	for _, k := range ordre {
		g := groupes[k]
		l := g[0]
		if k.bloc == "participationFinanciereDto" {
			p := PartDeclaree{Societe: texteDeclare(l.employeur), Parts: nombreDeclare(l.parts),
				Valeur: nombreDeclare(l.valeur), Commentaire: texteDeclare(l.commentaire)}
			if l.capital != "" {
				p.Capital = strings.ReplaceAll(l.capital, ".", ",") + " %"
			}
			if p.Valeur != "" {
				p.Valeur += " €"
			}
			if p.Societe == "" && p.Parts == "" && p.Valeur == "" {
				continue
			}
			d.Parts = append(d.Parts, p)
			continue
		}
		e := ElementDeclare{Ou: texteDeclare(l.employeur), Quoi: texteDeclare(l.description),
			Commentaire: texteDeclare(l.commentaire), Periode: periodeDeclaree(l.debut, l.fin)}
		if e.Ou == "" && e.Quoi == "" {
			continue
		}
		var montants []ligneDeclaration
		for _, x := range g {
			if x.annee > 0 && x.montant != nil {
				montants = append(montants, x)
			}
		}
		sort.SliceStable(montants, func(i, j int) bool { return montants[i].annee < montants[j].annee })
		e.SansRevenu = len(montants) > 0
		for _, x := range montants {
			if *x.montant != 0 {
				e.SansRevenu = false
			}
			e.Revenus = append(e.Revenus, fmt.Sprintf("%d : %s €", x.annee, milliersFR(int64(*x.montant))))
		}
		if e.SansRevenu {
			e.Revenus = nil
		}
		parBloc[k.bloc] = append(parBloc[k.bloc], e)
	}
	for _, b := range blocsDeclaration {
		if es := parBloc[b.bloc]; len(es) > 0 {
			d.Blocs = append(d.Blocs, BlocDeclaration{Titre: b.titre, Elements: es})
		}
	}
	return d
}

func texteDeclare(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "[Données non publiées]", "[non publié]"))
	if s == "[non publié]" || strings.EqualFold(s, "néant") {
		return ""
	}
	return s
}

func periodeDeclaree(debut, fin string) string {
	switch {
	case debut != "" && fin != "":
		return "de " + debut + " à " + fin
	case debut != "":
		return "depuis " + debut
	case fin != "":
		return "jusqu'en " + fin
	}
	return ""
}

func nombreDeclare(s string) string {
	s = strings.TrimSpace(s)
	if n, err := strconv.ParseInt(strings.ReplaceAll(s, " ", ""), 10, 64); err == nil {
		return milliersFR(n)
	}
	return s
}

func milliersFR(n int64) string {
	s := strconv.FormatInt(n, 10)
	signe := ""
	if strings.HasPrefix(s, "-") {
		signe, s = "−", s[1:]
	}
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + " " + s[i:]
	}
	return signe + s
}

func dateLongueFR(t time.Time) string {
	mois := [...]string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet",
		"août", "septembre", "octobre", "novembre", "décembre"}
	jour := strconv.Itoa(t.Day())
	if t.Day() == 1 {
		jour = "1er"
	}
	return fmt.Sprintf("%s %s %d", jour, mois[t.Month()-1], t.Year())
}

// SocietesCandidat : les lignes du registre, par catégorie.
type SocietesCandidat struct {
	Societes, Civiles, Publiques []SocieteCandidat
}

type SocieteCandidat struct {
	SIREN, Nom, Activite, Role, Creation string
	Cessee                               bool
	Page                                 string // /entreprise/<page>/
}

func loadSocietesCandidats(path string) (map[string]*SocietesCandidat, error) {
	recs, err := lireCSVCommente(path, 9)
	if err != nil {
		return nil, err
	}
	out := map[string]*SocietesCandidat{}
	for _, rec := range recs {
		slug, cat := rec[0], rec[1]
		s := out[slug]
		if s == nil {
			s = &SocietesCandidat{}
			out[slug] = s
		}
		l := SocieteCandidat{SIREN: rec[2], Nom: rec[3], Activite: rec[4], Role: rec[5],
			Creation: rec[6], Cessee: rec[7] == "cessée", Page: rec[8]}
		if l.Page == "" {
			return nil, fmt.Errorf("%s : page manquante pour %s", path, slug)
		}
		if rec[7] != "active" && rec[7] != "cessée" {
			return nil, fmt.Errorf("%s : état %q pour %s", path, rec[7], slug)
		}
		switch cat {
		case "SOCIETE":
			s.Societes = append(s.Societes, l)
		case "PUBLIC":
			s.Publiques = append(s.Publiques, l)
		case "CIVILE":
			if l.SIREN != "" || l.Nom != "" {
				return nil, fmt.Errorf("%s : une société civile ne porte ni nom ni SIREN (%s)", path, slug)
			}
			s.Civiles = append(s.Civiles, l)
		default:
			return nil, fmt.Errorf("%s : catégorie %q pour %s", path, cat, slug)
		}
	}
	return out, nil
}

// lireCSVCommente lit un CSV éditorial : lignes « # » ignorées, en-tête sauté.
func lireCSVCommente(path string, champs int) ([][]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comment = '#'
	r.FieldsPerRecord = champs
	recs, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s : %w", path, err)
	}
	if len(recs) == 0 {
		return nil, fmt.Errorf("%s : fichier vide", path)
	}
	return recs[1:], nil
}
