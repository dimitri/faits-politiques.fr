package inpi

// Repérer dans le texte des actes les sociétés (par leur numéro SIREN, sans
// ambiguïté) et les personnes (par leur prénom et leur nom, ce qui n'identifie
// personne : deux homonymes sont indiscernables). Une mention est une piste à
// vérifier sur la page, jamais un lien.

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var sirenRe = regexp.MustCompile(`\d{3}[ .\x{00a0}]?\d{3}[ .\x{00a0}]?\d{3}`)

// sirens rend les numéros à neuf chiffres du texte dont la clé est juste, en
// écartant les montants.
func sirens(texte string) []string {
	var out []string
	vus := map[string]bool{}
	for _, m := range sirenRe.FindAllStringIndex(texte, -1) {
		if m[0] > 0 && isDigit(texte[m[0]-1]) {
			continue
		}
		suite := strings.TrimLeft(texte[m[1]:], "  ")
		if (suite != "" && isDigit(suite[0])) || strings.HasPrefix(suite, "€") ||
			strings.HasPrefix(strings.ToLower(suite), "euro") || (len(suite) > 1 && suite[0] == ',' && isDigit(suite[1])) {
			continue
		}
		n := strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, texte[m[0]:m[1]])
		if !vus[n] && luhn(n) {
			vus[n] = true
			out = append(out, n)
		}
	}
	return out
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

func luhn(n string) bool {
	somme := 0
	for i := range len(n) {
		d := int(n[len(n)-1-i] - '0')
		if i%2 == 1 {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		somme += d
	}
	return somme%10 == 0 && somme > 0
}

var motRe = regexp.MustCompile(`\p{L}[\p{L}'’\-]*`)

// elisionRe : « d' » ou « l' » suivi d'une majuscule.
var elisionRe = regexp.MustCompile(`^[dlDL]['’]\p{Lu}`)

var particules = map[string]bool{"de": true, "du": true, "des": true, "d": true, "von": true, "van": true, "le": true, "la": true}

var civilites = map[string]bool{"M": true, "MM": true, "MME": true, "MMES": true, "MADAME": true, "MONSIEUR": true}

// jamais : des mots capitalisés des actes qui ne sont ni un prénom ni un nom.
var jamais = map[string]bool{"LE": true, "LA": true, "LES": true, "DE": true, "DU": true, "DES": true, "SOCIETE": true,
	"CONSEIL": true, "ASSEMBLEE": true, "ADMINISTRATEUR": true, "PRESIDENT": true, "DIRECTEUR": true, "GENERAL": true,
	"FRANCE": true, "PARIS": true, "MONSIEUR": true, "MADAME": true, "ARTICLE": true, "ANNEXE": true,
	"AGENT": true, "ADMINISTRATIF": true, "ASSOCIE": true, "ASSOCIEE": true, "TITLE": true, "DIVIDEND": true}

// interdit : un des mots (« Président-Directeur » en compte deux) n'est pas un nom.
func interdit(cle string) bool {
	for _, m := range strings.Fields(cle) {
		if jamais[m] {
			return true
		}
	}
	return false
}

// plausible écarte les débris que l'OCR tire des tableaux : un prénom de deux
// lettres, ou un nom fait seulement de mots aussi courts.
func plausible(prenom string, nom []string) bool {
	if len(prenom) < 3 {
		return false
	}
	for _, m := range nom {
		if len(m) >= 3 && !particules[strings.ToLower(m)] {
			return true
		}
	}
	return false
}

type mot struct {
	brut, cle  string
	debut, fin int
}

// lexique dit ce qui est un prénom et ce qui est un mot courant.
type lexique struct {
	prenoms  map[string]bool // prénoms normalisés fréquents au registre
	courants map[string]bool // mots vus en minuscules dans les actes
}

func capitale(s string) bool {
	for _, r := range s {
		return unicode.IsUpper(r)
	}
	return false
}

// colles : deux mots qu'une seule suite d'espaces sépare (au plus un retour à
// la ligne), donc susceptibles de former un nom.
func colles(texte string, a, b mot) bool {
	entre := texte[a.fin:b.debut]
	return strings.TrimSpace(entre) == "" && strings.Count(entre, "\n") <= 1
}

// personnes rend les « prénom nom » du texte : clé normalisée et écriture lue.
func (l lexique) personnes(texte string) map[string]string {
	var mots []mot
	for _, m := range motRe.FindAllStringIndex(texte, -1) {
		debut := m[0]
		// « d'Agnès » : l'article élidé n'est pas une partie du prénom.
		if e := elisionRe.FindString(texte[debut:m[1]]); e != "" {
			_, majuscule := utf8.DecodeLastRuneInString(e)
			debut += len(e) - majuscule
		}
		brut := texte[debut:m[1]]
		mots = append(mots, mot{brut: brut, cle: normalize(brut), debut: debut, fin: m[1]})
	}
	out := map[string]string{}
	for i := 0; i < len(mots); i++ {
		p := mots[i]
		if !capitale(p.brut) || interdit(p.cle) || p.cle == "" {
			continue
		}
		// Après « M. » ou « Mme », un prénom inconnu du registre est admis.
		civil := i > 0 && civilites[mots[i-1].cle] && strings.Trim(texte[mots[i-1].fin:p.debut], " .\n") == ""
		if !civil && !l.prenoms[p.cle] {
			continue
		}
		var nom []string
		propres, fin := 0, i
		for j := i + 1; j < len(mots) && propres < 3; j++ {
			m := mots[j]
			if !colles(texte, mots[j-1], m) {
				break
			}
			if particules[strings.ToLower(m.brut)] {
				nom = append(nom, m.cle)
				continue
			}
			if !capitale(m.brut) || interdit(m.cle) || len([]rune(m.brut)) < 2 {
				break
			}
			// Un deuxième prénom ou un nom : un mot courant arrête la lecture.
			if l.courants[m.cle] {
				break
			}
			nom, propres, fin = append(nom, m.cle), propres+1, j
		}
		if propres == 0 {
			continue
		}
		for len(nom) > 0 && particules[strings.ToLower(nom[len(nom)-1])] {
			nom = nom[:len(nom)-1]
		}
		if !plausible(p.cle, nom) {
			continue
		}
		out[p.cle+" "+strings.Join(nom, " ")] = strings.Join(strings.Fields(texte[p.debut:mots[fin].fin]), " ")
		i = fin
	}
	return out
}

var minusculeRe = regexp.MustCompile(`(?:^|[^\p{L}'’\-])(\p{Ll}{3,})`)

func (l lexique) apprendre(texte string, vus map[string]int) {
	for _, m := range minusculeRe.FindAllStringSubmatch(texte, -1) {
		k := normalize(m[1])
		vus[k]++
		if vus[k] >= 3 {
			l.courants[k] = true
		}
	}
}

// Mentions relève à nouveau les noms des actes d'une société.
func Mentions(ctx context.Context, pool *pgxpool.Pool, siren string) (societes, personnes int, err error) {
	l := lexique{prenoms: map[string]bool{}, courants: map[string]bool{}}
	rows, err := pool.Query(ctx, `SELECT prenom FROM inpi.personne WHERE prenom <> '' GROUP BY prenom HAVING count(*) >= 200`)
	if err != nil {
		return 0, 0, err
	}
	prenoms, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, 0, err
	}
	for _, p := range prenoms {
		l.prenoms[p] = true
	}

	type page struct {
		Acte  string
		Page  int
		Texte string
	}
	rows, err = pool.Query(ctx, `SELECT p.acte_id, p.page, p.texte FROM inpi.acte_page p
		JOIN inpi.acte a ON a.id = p.acte_id WHERE a.siren = $1 ORDER BY 1, 2`, siren)
	if err != nil {
		return 0, 0, err
	}
	pages, err := pgx.CollectRows(rows, pgx.RowToStructByPos[page])
	if err != nil {
		return 0, 0, err
	}
	if len(pages) == 0 {
		return 0, 0, fmt.Errorf("aucune page lue pour %s : lancer d'abord « inpi ocr »", siren)
	}
	vus := map[string]int{}
	for _, p := range pages {
		l.apprendre(p.Texte, vus)
	}

	// Seuls les numéros que le registre connaît sont retenus.
	var candidats []string
	for _, p := range pages {
		candidats = append(candidats, sirens(p.Texte)...)
	}
	rows, err = pool.Query(ctx, `SELECT siren, coalesce(denomination, siren) FROM inpi.entreprise WHERE siren = ANY($1)`, candidats)
	if err != nil {
		return 0, 0, err
	}
	noms := map[string]string{}
	var s, d string
	if _, err := pgx.ForEachRow(rows, []any{&s, &d}, func() error { noms[s] = d; return nil }); err != nil {
		return 0, 0, err
	}

	var lignes [][]any
	uniquesS, uniquesP := map[string]bool{}, map[string]bool{}
	for _, p := range pages {
		for _, n := range sirens(p.Texte) {
			if nom, ok := noms[n]; ok && n != siren {
				lignes, uniquesS[n] = append(lignes, []any{p.Acte, p.Page, "societe", n, nom}), true
			}
		}
		for cle, lu := range l.personnes(p.Texte) {
			lignes, uniquesP[cle] = append(lignes, []any{p.Acte, p.Page, "personne", cle, lu}), true
		}
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM inpi.acte_mention WHERE acte_id IN (SELECT id FROM inpi.acte WHERE siren = $1)`, siren); err != nil {
		return 0, 0, err
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"inpi", "acte_mention"},
		[]string{"acte_id", "page", "genre", "cle", "libelle"}, pgx.CopyFromRows(lignes)); err != nil {
		return 0, 0, err
	}
	return len(uniquesS), len(uniquesP), tx.Commit(ctx)
}

// RapportMentions écrit en CSV les noms relevés dans les actes d'une société,
// avec ce que le corpus sait d'eux.
func RapportMentions(ctx context.Context, pool *pgxpool.Pool, siren string, w io.Writer) (int, error) {
	const clean = `btrim(regexp_replace(upper(public.unaccent(%s)), '[^A-Z]+', ' ', 'g'))`
	rows, err := pool.Query(ctx, `
		WITH m AS (
			SELECT x.genre, x.cle, mode() WITHIN GROUP (ORDER BY x.libelle) AS libelle,
			       count(DISTINCT x.acte_id) AS actes, count(*) AS pages,
			       min(a.date_depot) AS premier, max(a.date_depot) AS dernier,
			       (array_agg(x.acte_id || ' p.' || x.page ORDER BY a.date_depot, x.page))[1] AS exemple
			  FROM inpi.acte_mention x JOIN inpi.acte a ON a.id = x.acte_id
			 WHERE a.siren = $1
			 GROUP BY 1, 2),
		poste AS (
			SELECT DISTINCT p.prenom || ' ' || n AS cle
			  FROM inpi.mandat_social s JOIN inpi.personne p ON p.id = s.personne_id,
			       LATERAL unnest(ARRAY[p.nom, nullif(p.nom_usage, '')]) AS n
			 WHERE s.siren = $1 AND s.actif IS DISTINCT FROM false AND n IS NOT NULL),
		-- core.mandate ne porte les ministres que depuis 2007 : les décrets de
		-- composition, lus depuis 1990, comblent l'écart pour les noms.
		national AS (
			SELECT cle, string_agg(DISTINCT quoi, ' ' ORDER BY quoi) AS mandats
			  FROM (
				SELECT split_part(`+fmt.Sprintf(clean, "c.given_name")+`, ' ', 1) || ' ' || `+fmt.Sprintf(clean, "c.family_name")+` AS cle,
				       md.mandate_type::text AS quoi
				  FROM core.person c JOIN core.mandate md ON md.person_id = c.id
				 WHERE md.mandate_type::text IN ('MINISTRE', 'DEPUTE', 'SENATEUR', 'DEPUTE_EUROPEEN', 'PRESIDENT_REPUBLIQUE')
				UNION ALL
				SELECT split_part(`+fmt.Sprintf(clean, "g.prenom")+`, ' ', 1) || ' ' || `+fmt.Sprintf(clean, "g.nom")+`, 'GOUVERNEMENT'
				  FROM core.gouvernement_membre g
			  ) t
			 GROUP BY 1)
		SELECT m.genre, m.cle, m.libelle, m.actes, m.pages, coalesce(m.premier::text, ''), coalesce(m.dernier::text, ''),
		       CASE WHEN m.genre = 'personne' THEN CASE WHEN poste.cle IS NULL THEN 'non' ELSE 'oui' END ELSE '' END,
		       coalesce(national.mandats, ''), m.exemple
		  FROM m
		  LEFT JOIN poste ON m.genre = 'personne' AND poste.cle = m.cle
		  LEFT JOIN national ON m.genre = 'personne' AND national.cle = m.cle
		 ORDER BY m.genre, m.actes DESC, m.cle`, siren)
	if err != nil {
		return 0, err
	}
	out := csv.NewWriter(w)
	if err := out.Write([]string{"genre", "cle", "lu", "actes", "pages", "premier_depot", "dernier_depot",
		"dirigeant_en_poste", "homonyme_mandat_national", "exemple"}); err != nil {
		return 0, err
	}
	n := 0
	for rows.Next() {
		v, err := rows.Values()
		if err != nil {
			return n, err
		}
		ligne := make([]string, len(v))
		for i := range v {
			ligne[i] = fmt.Sprint(v[i])
		}
		if err := out.Write(ligne); err != nil {
			return n, err
		}
		n++
	}
	out.Flush()
	if err := rows.Err(); err != nil {
		return n, err
	}
	return n, out.Error()
}
