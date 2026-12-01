package sitegen

import (
	"context"
	"encoding/csv"
	"fmt"
	"html/template"
	"os"
	"sort"
	"strings"

	"github.com/faits-politiques/faits-politiques/internal/communes"
	"github.com/jackc/pgx/v5/pgxpool"
)

// loadPersons charge les personnes, leurs mandats, leurs appartenances et le
// décompte de leurs positions. ABSENT et NON_VOTING sont comptés à part : ce
// sont des données manquantes, pas des positions.
func loadPersons(ctx context.Context, pool *pgxpool.Pool, totalElections int) (map[string]*Person, error) {
	persons := map[string]*Person{}
	byID := map[int64]*Person{}

	// Seules les personnes ayant un mandat ou un vote DANS LE PÉRIMÈTRE COUVERT
	// reçoivent une fiche. Le fichier « tous acteurs » de l'Assemblée remonte à
	// plusieurs législatures : publier des milliers de fiches vides donnerait
	// l'illusion d'une couverture qui n'existe pas.
	//
	// Le filtre porte sur les mandats NATIONAUX. Depuis l'ingestion du RNE,
	// core.mandate compte 613 256 lignes, dont 508 788 conseillers municipaux :
	// un simple « a un mandat » produisait 514 410 fiches, presque toutes vides
	// de tout vote, et un site de 500 000 pages. Les élus locaux sont documentés
	// par la fiche de leur COMMUNE (docs/mairies-conception.md), pas par une
	// fiche personnelle sans contenu.
	// mv.person_actif (internal/matview) porte déjà ce filtre — plus le
	// scan de core.person (515 374 lignes) que cette requête refaisait à
	// chaque construction.
	rows, err := pool.Query(ctx, `SELECT id, slug, given_name, family_name FROM mv.person_actif`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		p := &Person{}
		if err := rows.Scan(&p.ID, &p.Slug, &p.FirstName, &p.Name); err != nil {
			return nil, err
		}
		persons[p.Slug] = p
		byID[p.ID] = p
	}
	rows.Close()

	// Les mandats conservés alors que le répertoire des élus ne les mentionne
	// plus : leur borne haute n'est pas une date de fin publiée.
	unpublished := map[termKey]bool{}
	rows, err = pool.Query(ctx, `
		SELECT person_id, mandate_type::text, lower(validity)::text
		FROM core.mandate WHERE cause_fin = $1`, communes.CauseAbsentRNE)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var k termKey
		if err := rows.Scan(&k.person, &k.mandateType, &k.start); err != nil {
			return nil, err
		}
		unpublished[k] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	// mv.mandate_actif (internal/matview) ne porte déjà que les mandats des
	// personnes actives — plus le scan de core.mandate (617 196 lignes,
	// dont 508 788 conseillers municipaux) que cette requête refaisait,
	// filtrant seulement APRÈS coup en Go.
	rows, err = pool.Query(ctx, `
		SELECT person_id, mandate_type::text, coalesce(constituency,''),
		       coalesce(role,''), coalesce(portefeuille,''),
		       lower(validity)::text, coalesce(upper(validity)::text,''),
		       coalesce(commune_code,'')
		FROM mv.mandate_actif ORDER BY lower(validity) DESC`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int64
		var m Term
		var start, end string
		if err := rows.Scan(&id, &m.Type, &m.District, &m.Role, &m.Portfolio, &start, &end,
			&m.MunicipalityCode); err != nil {
			return nil, err
		}
		m.Period = period(start, end)
		m.StartISO, m.EndISO = start, end
		if unpublished[termKey{id, m.Type, start}] {
			m.EndUnpublished = true
			m.Period = periodUnpublishedEnd(start, end)
		}
		if p, ok := byID[id]; ok {
			p.Terms = append(p.Terms, m)
			if p.Term == "" && !m.EndUnpublished {
				p.Term = strings.ToLower(m.Type)
				if m.Type == "MINISTRE" && m.Role != "" {
					p.Term = m.Role
				}
				if m.District != "" {
					p.Term += " — " + m.District
				}
			}
		}
	}
	rows.Close()

	// mv.affiliation_actif (internal/matview) ne porte déjà que les
	// appartenances des personnes actives, nom d'organisation déjà joint —
	// plus le scan sans filtre de core.affiliation (173 868 lignes) que
	// cette requête refaisait.
	rows, err = pool.Query(ctx, `
		SELECT person_id, organization_nom, organization_kind::text, declared_via::text,
		       lower(validity)::text, coalesce(upper(validity)::text,''),
		       upper_inf(validity)
		FROM mv.affiliation_actif
		ORDER BY organization_kind, lower(validity) DESC`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int64
		var a Affil
		var start, end string
		var current bool
		if err := rows.Scan(&id, &a.Name, &a.Kind, &a.Via, &start, &end, &current); err != nil {
			return nil, err
		}
		a.Period = period(start, end)
		a.Kind = map[string]string{
			"PARLIAMENTARY_GROUP": "groupe parlementaire",
			"PARTY":               "parti",
		}[a.Kind]
		a.Via = map[string]string{
			"INSTITUTION":       "publié par l'Assemblée",
			"PARTY_DECLARATION": "déclaratif",
			"JO_RATTACHEMENT":   "rattachement publié au JO",
			"EP_DECLARATION":    "publié par le Parlement européen",
		}[a.Via]
		if p, ok := byID[id]; ok {
			p.Affiliations = append(p.Affiliations, a)
			_ = current
		}
	}
	rows.Close()

	// Le groupe courant est celui du DERNIER vote enregistré : c'est une donnée
	// de relevé, datée et sourcée, là où les fichiers de mandats publiés ne
	// portent pas les groupes de la 17e législature. mv.scrutin_vote_nominal
	// (internal/matview) remplace le JOIN sur la totalité de core.ballot.
	rows, err = pool.Query(ctx, `
		SELECT DISTINCT ON (mv.person_id) mv.person_id, mv.organisation_nom
		FROM mv.scrutin_vote_nominal mv
		JOIN core.scrutin s ON s.id = mv.scrutin_id
		WHERE mv.organization_id IS NOT NULL
		ORDER BY mv.person_id, s.date_seance DESC`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int64
		var g string
		if err := rows.Scan(&id, &g); err != nil {
			return nil, err
		}
		if p, ok := byID[id]; ok {
			p.Group = g
		}
	}
	rows.Close()

	// mv.person_position_brute (internal/matview) — PAS mv.scrutin_vote_nominal
	// ici, à la différence des autres requêtes de ce fichier : ce décompte
	// veut la position D'ORIGINE (position, sans coalesce avec
	// position_rectifiee) — la matvue scrutin_vote_nominal, elle, porte déjà
	// la correction (comme groupBreakdown/nominalVotes le veulent, eux). Les
	// deux sont des choix légitimes mais différents ; les confondre
	// changerait silencieusement le décompte de 1 612 bulletins rectifiés.
	rows, err = pool.Query(ctx, `
		SELECT person_id, position, nombre_votes
		FROM mv.person_position_brute`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int64
		var pos string
		var n int
		if err := rows.Scan(&id, &pos, &n); err != nil {
			return nil, err
		}
		p, ok := byID[id]
		if !ok {
			continue
		}
		switch pos {
		case "FOR":
			p.For = n
		case "AGAINST":
			p.Against = n
		case "ABSTAIN":
			p.Abstention = n
		default:
			p.NonVoter += n
		}
	}
	rows.Close()

	for _, p := range persons {
		p.Expressed = p.For + p.Against + p.Abstention
		p.HasVotes = p.Expressed+p.NonVoter > 0
		if totalElections > 0 {
			p.PctExpressed = p.Expressed * 100 / totalElections
		}
		// Répartition des positions EXPRIMÉES : les absents en sont exclus,
		// faute de quoi la barre mesurerait l'assiduité.
		if p.Expressed > 0 {
			p.PctFor = p.For * 100 / p.Expressed
			p.PctAgainst = p.Against * 100 / p.Expressed
			p.PctAbst = 100 - p.PctFor - p.PctAgainst
		}
	}
	return persons, nil
}

// loadVotesBulk lit mv.person_dernier_vote (internal/matview) — plus le
// fenêtrage SQL sur la totalité de core.ballot/core.scrutin que cette
// fonction refaisait à chaque construction (déjà en un seul aller-retour,
// pas une requête par personne, mais toujours un passage complet sur le
// fait brut). La matvue plafonne à 100 rangs ; limit (60 aujourd'hui) reste
// le tri final affiché.
func loadVotesBulk(ctx context.Context, pool *pgxpool.Pool, persons map[string]*Person, limit int) error {
	if limit > 100 {
		// mv.person_dernier_vote (db/migrations/0156) ne garde que les 100
		// premiers rangs par personne : au-delà, silencieusement tronquer
		// serait servir une page fausse. Une vraie limite plus haute
		// demande d'abord d'élargir la matvue (une nouvelle migration).
		return fmt.Errorf("loadVotesBulk : limite %d > 100, la matvue mv.person_dernier_vote n'en garde pas plus", limit)
	}
	var ids []int64
	byID := map[int64]*Person{}
	for _, p := range persons {
		if p.HasVotes {
			ids = append(ids, p.ID)
			byID[p.ID] = p
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := pool.Query(ctx, `
		SELECT person_id, scrutin_slug, objet, date_txt, position, rectifiee, resultat
		FROM mv.person_dernier_vote
		WHERE person_id = ANY($1) AND rang <= $2
		ORDER BY person_id, rang`, ids, limit)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var pid int64
		var v Vote
		if err := rows.Scan(&pid, &v.Slug, &v.Object, &v.Date, &v.Position, &v.Adjusted, &v.Result); err != nil {
			return err
		}
		v.PositionFr = positionFr[v.Position]
		// Même traitement que les titres de fiches : coupé avant les
		// signataires, première lettre en capitale. Aucun mot ajouté.
		v.Object, _ = TitleShort(v.Object)
		v.Result = map[string]string{
			"ADOPTE": "adopté", "REJETE": "rejeté", "": "non publié",
		}[v.Result]
		byID[pid].Votes = append(byID[pid].Votes, v)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, p := range byID {
		p.VotesShown = len(p.Votes)
	}
	return nil
}

// loadCandidates lit la décision éditoriale et la rapproche des personnes
// connues. Un candidat sans correspondance n'est pas une erreur : c'est le cas
// courant d'un maire, d'un sénateur ou d'un eurodéputé, et la fiche doit le dire.
func loadCandidates(path string, persons map[string]*Person) ([]*Candidate, error) {
	f, err := os.Open(path)
	if err != nil {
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
	if len(recs) < 2 {
		return nil, fmt.Errorf("%s : aucun candidat", path)
	}
	idx := map[string]int{}
	for i, h := range recs[0] {
		idx[strings.TrimSpace(h)] = i
	}
	get := func(rec []string, k string) string {
		if i, ok := idx[k]; ok && i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}

	var out []*Candidate
	for _, rec := range recs[1:] {
		c := &Candidate{
			Slug: get(rec, "slug"), Name: get(rec, "nom"), FirstName: get(rec, "prenom"),
			Organization: get(rec, "organisation"), Status: get(rec, "statut"),
			OrganizationSlug: get(rec, "organisation_slug"),
			DateDeclaration:  get(rec, "date_declaration"), SourceURL: get(rec, "source_url"),
			SourceConsulted: get(rec, "source_consultee"), SiteCampaign: get(rec, "site_campagne"),
			Note:           get(rec, "note"),
			DateWithdrawal: get(rec, "date_retrait"), WithdrawalSourceURL: get(rec, "source_retrait"),
		}
		if c.Slug == "" {
			continue
		}
		c.Person = persons[c.Slug] // rapprochement déterministe par slug
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool {
		return KeySort(out[i].Name+" "+out[i].FirstName) < KeySort(out[j].Name+" "+out[j].FirstName)
	})
	return out, nil
}

// markCandidatesWithJudicialFacts signale, sur la fiche d'un candidat, que le
// dossier des décisions de condamnation (docs/candidats-condamnations.md) en dit
// quelque chose : le lien n'apparaît que s'il y a un fait chargé, jamais pour tous
// les candidats — son absence ne veut pas dire « aucune condamnation », et la page
// du dossier le dit.
func markCandidatesWithJudicialFacts(ctx context.Context, pool *pgxpool.Pool, cands []*Candidate) error {
	rows, err := pool.Query(ctx, `
		SELECT DISTINCT p.slug FROM ref.fait_dossier f JOIN core.person p ON p.id = f.person_id
		WHERE f.dossier = 'candidats-condamnations'`)
	if err != nil {
		return err
	}
	defer rows.Close()
	has := map[string]bool{}
	for rows.Next() {
		var slug string
		if err := rows.Scan(&slug); err != nil {
			return err
		}
		has[slug] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, c := range cands {
		c.Justice = has[c.Slug]
	}
	return nil
}

func period(start, end string) string {
	if end == "" {
		return "depuis le " + fr(start)
	}
	return "du " + fr(start) + " au " + fr(end)
}

// termKey désigne un mandat sans identifiant : la personne, le type et le début.
type termKey struct {
	person             int64
	mandateType, start string
}

// periodUnpublishedEnd dit ce qu'on sait d'un mandat sorti du répertoire des
// élus : depuis quand il courait, et à quelle date il n'y est plus. Cette
// seconde date n'est pas présentée comme une fin.
func periodUnpublishedEnd(start, absent string) string {
	return "depuis le " + fr(start) + " ; fin non publiée (n’est plus au répertoire des élus au " +
		fr(absent) + ")"
}

// currentTerm rend le mandat qui sert de libellé court : le premier dont la
// fin n'est pas inconnue, à défaut le premier.
func currentTerm(terms []Term) (Term, bool) {
	for _, t := range terms {
		if !t.EndUnpublished {
			return t, true
		}
	}
	if len(terms) == 0 {
		return Term{}, false
	}
	return terms[0], true
}

func fr(iso string) string {
	if len(iso) < 10 {
		return iso
	}
	return iso[8:10] + "/" + iso[5:7] + "/" + iso[0:4]
}

var _ = template.HTMLEscapeString
