package an

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/faits-politiques/faits-politiques/internal/bulkload"
	"github.com/faits-politiques/faits-politiques/internal/logs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type scrutin struct {
	UID         flexStr `json:"uid"`
	Numero      flexStr `json:"numero"`
	Legislature flexStr `json:"legislature"`
	DateScrutin flexStr `json:"dateScrutin"`
	TypeVote    struct {
		CodeTypeVote    flexStr `json:"codeTypeVote"`
		LibelleTypeVote flexStr `json:"libelleTypeVote"`
	} `json:"typeVote"`
	Sort struct {
		Code flexStr `json:"code"`
	} `json:"sort"`
	Titre string `json:"titre"`
	Objet struct {
		Libelle string `json:"libelle"`
	} `json:"objet"`
	VotePublicationMode flexStr `json:"modePublicationDesVotes"`
	VoteSummary         struct {
		VoterCount flexStr `json:"nombreVotants"`
		Tally      struct {
			Pour        flexStr `json:"pour"`
			Contre      flexStr `json:"contre"`
			Abstentions flexStr `json:"abstentions"`
		} `json:"decompte"`
	} `json:"syntheseVote"`
	VoteBreakdown struct {
		Body struct {
			Groups struct {
				Group json.RawMessage `json:"groupe"`
			} `json:"groupes"`
		} `json:"organe"`
	} `json:"ventilationVotes"`
	Corrections json.RawMessage `json:"miseAuPoint"`
}

type groupVote struct {
	BodyRef flexStr `json:"organeRef"`
	Vote    struct {
		MajorityPosition flexStr                    `json:"positionMajoritaire"`
		NominalTally     map[string]json.RawMessage `json:"decompteNominatif"`
		VoteTally        map[string]flexStr         `json:"decompteVoix"`
	} `json:"vote"`
}

type voter struct {
	ActeurRef    flexStr `json:"acteurRef"`
	ByDelegation flexStr `json:"parDelegation"`
}

// Correspondance entre les catégories du décompte AN et les positions du modèle.
// ABSENT et NON_VOTING ne sont pas des positions politiques : ce sont des
// données manquantes, et aucun calcul de proximité ne doit les traiter autrement.
var positionOf = map[string]string{
	"pours":                 "FOR",
	"contres":               "AGAINST",
	"abstentions":           "ABSTAIN",
	"nonVotants":            "ABSENT",
	"nonVotantsVolontaires": "NON_VOTING",
}

func votersIn(raw json.RawMessage) []voter {
	if len(raw) == 0 {
		return nil
	}
	var box struct {
		Votant json.RawMessage `json:"votant"`
	}
	if err := json.Unmarshal(raw, &box); err != nil {
		return nil
	}
	var out []voter
	for _, e := range asSlice(box.Votant) {
		var v voter
		if err := json.Unmarshal(e, &v); err == nil && v.ActeurRef != "" {
			out = append(out, v)
		}
	}
	return out
}

type ballotRow struct {
	scrutinID  int64
	personID   int64
	orgID      *int64
	position   string
	delegation bool
	corrected  *string
}

// watermarkScrutins identifie, dans core.ingest_watermark, l'état de
// raw.record que normalizeScrutins a déjà digéré — voir rawWatermark et
// db/migrations/0172_ingest_watermark.sql.
const watermarkScrutins = "an-scrutins"

// normalizeScrutins reconstruit core.scrutin/core.ballot pour l'Assemblée.
//
// unchanged, reason, count et highWater viennent de l'appelant (Normalize) :
// la décision de sauter cette reconstruction doit être prise UNE SEULE FOIS,
// avant la transaction de remise à zéro qui précède l'appel à cette
// fonction — cette transaction efface déjà core.ballot pour l'Assemblée
// avant que normalizeScrutins ne soit atteinte, donc si elle décidait seule
// de sauter son travail, elle laisserait la table vide en croyant l'avoir
// juste sautée. reason explique pourquoi ce n'est PAS le cas (scrutins
// changés, organisations changées, ou premier passage) ; vide quand
// unchanged est vrai. Voir Normalize pour le calcul des deux.
func normalizeScrutins(ctx context.Context, pool *pgxpool.Pool,
	personByUID map[string]int64, orgByUID map[string]int64,
	unchanged bool, reason string, count, highWater int64) (int, int, error) {

	legIDs, err := ensureLegislatures(ctx, pool)
	if err != nil {
		return 0, 0, err
	}

	if unchanged {
		var nScr, nBal int
		if err := pool.QueryRow(ctx,
			`SELECT count(*) FROM core.scrutin WHERE institution = 'ASSEMBLEE_NATIONALE'`).Scan(&nScr); err != nil {
			return 0, 0, err
		}
		if err := pool.QueryRow(ctx, `
			SELECT count(*) FROM core.ballot b JOIN core.scrutin s ON s.id = b.scrutin_id
			 WHERE s.institution = 'ASSEMBLEE_NATIONALE'`).Scan(&nBal); err != nil {
			return 0, 0, err
		}
		// count == 0 && nScr == 0 : rien n'a jamais été chargé, un état
		// légitime. Sinon, nScr == 0 ou nBal == 0 alors que raw.record porte
		// des scrutins est un état impossible en fonctionnement normal —
		// quelqu'un ou quelque chose a vidé ces tables sans passer par ici
		// (Normalize() a par ailleurs sauté leur propre remise à zéro en se
		// fiant à ce même repère). Ce garde-fou coûte deux requêtes déjà
		// indexées ; ne pas l'avoir ferait confiance à un repère devenu faux.
		if (nScr > 0 && nBal > 0) || count == 0 {
			logs.Notice(fmt.Sprintf("votes unchanged since last run, skipping rebuild (%s, %s)",
				logs.Plural(nScr, "roll-call vote"), logs.Plural(nBal, "individual ballot")))
			return nScr, nBal, nil
		}
		reason = "watermark says unchanged but core.scrutin/core.ballot looks empty"
	}
	logs.Notice("cache invalidated: " + reason)

	rows, err := pool.Query(ctx,
		`SELECT DISTINCT ON (natural_key) payload FROM raw.record
		  WHERE record_type = 'an.scrutin'
		  ORDER BY natural_key, extracted_at DESC, id DESC`)
	if err != nil {
		return 0, 0, err
	}
	var all []scrutin
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return 0, 0, err
		}
		var s scrutin
		if err := json.Unmarshal(raw, &s); err != nil {
			continue
		}
		all = append(all, s)
	}
	rows.Close()

	// Granularité/résultat/objet calculés une fois par scrutin, en Go, avant
	// toute écriture — un seul aller-retour COPY + INSERT...SELECT...
	// RETURNING pour les 8 000+ scrutins d'une législature plutôt qu'un
	// QueryRow chacun (le blocage que ce commentaire répare : voir la
	// session qui l'a introduit). Aucune contrainte d'exclusion sur
	// core.scrutin — (institution, source_uid) est une clé unique ordinaire
	// — donc aucune dépendance à l'ordre des lignes, contrairement à
	// copyMandates plus haut dans ce paquet.
	rows2 := make([]scrutinRow, 0, len(all))
	for _, s := range all {
		// The legislature comes from the ballot itself (the source's "legislature"
		// field), never from a constant: three archives, one per legislature,
		// feed the same kind of record.
		leg := s.Legislature.String()
		// A ballot of the Congress (meeting at Versailles, uid "VTCG...") is
		// numbered separately: no. 1 of the 16th legislature exists twice, in the
		// Assembly and in the Congress, and the second is not an Assembly ballot.
		// Outside the scope of this connector, reported rather than filed under a
		// number that is not its own.
		if !strings.HasPrefix(s.UID.String(), "VTANR") {
			logs.Notice("ballot " + s.UID.String() + ": not an Assembly ballot (Congress), skipped")
			continue
		}
		legID, ok := legIDs[leg]
		if !ok {
			logs.Notice("ballot " + s.UID.String() + ": unknown legislature " + strconv.Quote(leg) + ", skipped")
			continue
		}
		// La granularité décrit ce que la SOURCE publie, jamais ce qu'on
		// aimerait avoir (docs/perimetre.md §2.4).
		gran := "GROUP"
		if strings.EqualFold(s.VotePublicationMode.String(), "DecompteNominatif") {
			gran = "INDIVIDUAL"
		}
		resultat := strings.ToUpper(s.Sort.Code.String())
		switch resultat {
		case "ADOPTÉ", "ADOPTE":
			resultat = "ADOPTE"
		case "REJETÉ", "REJETE":
			resultat = "REJETE"
		default:
			resultat = ""
		}
		objet := s.Objet.Libelle
		if objet == "" {
			objet = s.Titre
		}
		rows2 = append(rows2, scrutinRow{
			uid: s.UID.String(), slug: "an-" + leg + "-" + s.Numero.String(), numero: s.Numero.String(),
			legID: legID,
			date:  s.DateScrutin.String(), gran: gran, objet: objet,
			typeVote: s.TypeVote.LibelleTypeVote.String(), resultat: resultat,
			votants: s.VoteSummary.VoterCount.Int(), pour: s.VoteSummary.Tally.Pour.Int(),
			contre: s.VoteSummary.Tally.Contre.Int(), abstentions: s.VoteSummary.Tally.Abstentions.Int(),
		})
	}

	sidByUID, err := copyScrutins(ctx, pool, rows2)
	if err != nil {
		return 0, 0, err
	}
	nScrutins := len(sidByUID)

	var ballots []ballotRow
	for _, s := range all {
		sid, ok := sidByUID[s.UID.String()]
		if !ok {
			continue // anomalie déjà signalée par copyScrutins, jamais ici en double
		}
		gran := "GROUP"
		if strings.EqualFold(s.VotePublicationMode.String(), "DecompteNominatif") {
			gran = "INDIVIDUAL"
		}

		// Mises au point : à l'AN, un député peut corriger son vote APRÈS le
		// scrutin. Cela modifie le relevé nominatif sans modifier le résultat
		// officiel — les deux sont stockés séparément.
		corrections := map[string]string{}
		if len(s.Corrections) > 0 {
			var mp map[string]json.RawMessage
			if json.Unmarshal(s.Corrections, &mp) == nil {
				for cat, pos := range positionOf {
					for _, v := range votersIn(mp[cat]) {
						corrections[v.ActeurRef.String()] = pos
					}
				}
			}
		}

		seen := map[int64]bool{}
		for _, graw := range asSlice(s.VoteBreakdown.Body.Groups.Group) {
			var g groupVote
			if err := json.Unmarshal(graw, &g); err != nil {
				continue
			}
			if gran == "GROUP" {
				if err := insertGroupBallot(ctx, pool, sid, g, orgByUID); err != nil {
					return 0, 0, err
				}
				continue
			}
			// Le groupe sous lequel la source enregistre ce vote, ce jour-là.
			var orgID *int64
			if id, ok := orgByUID[g.BodyRef.String()]; ok {
				orgID = &id
			}
			for cat, pos := range positionOf {
				for _, v := range votersIn(g.Vote.NominalTally[cat]) {
					pid, ok := personByUID[v.ActeurRef.String()]
					if !ok || seen[pid] {
						continue
					}
					seen[pid] = true
					b := ballotRow{
						scrutinID:  sid,
						personID:   pid,
						orgID:      orgID,
						position:   pos,
						delegation: v.ByDelegation.String() == "true",
					}
					if r, ok := corrections[v.ActeurRef.String()]; ok && r != pos {
						b.corrected = &r
					}
					ballots = append(ballots, b)
				}
			}
		}
	}

	// TRUNCATE core.ballot était écrit ici, sans portée. Il a détruit les
	// 1 970 025 votes du Parlement européen — quatrième fois qu'une remise à
	// zéro déborde son périmètre dans ce projet, et la première où un TRUNCATE
	// subsistait alors que le connecteur voisin porte un commentaire
	// expliquant pourquoi il n'en faut pas.
	//
	// Un connecteur ne détruit QUE ce qu'il produit. La portée est ici celle de
	// l'Assemblée, et elle est exprimée par une jointure sur l'institution du
	// scrutin, jamais par la table entière.
	//
	// len(ballots) est déjà connu ici (le slice est bâti juste au-dessus) :
	// un NOTICE avant le DELETE+COPY, gratuit, plutôt qu'une commande qui
	// semble bloquée pendant que Postgres réécrit plus d'un million de lignes.
	logs.Notice(fmt.Sprintf("rebuilding %s (this takes a while)", logs.Plural(len(ballots), "ballot")))
	// Une transaction explicite, ici, pour que bulkload.WithoutFKConstraints
	// puisse retirer/réinstaller les FK de core.ballot autour du MERGE :
	// sûr vis-à-vis de senat/europe (qui écrivent aussi dans core.ballot) car
	// normalize précède les deux dans le graphe de dépendance de l'ingestion
	// (internal/ingest/catalogue.go) — aucun des deux ne démarre avant que
	// cette transaction n'ait committé.
	//
	// MERGE plutôt que DELETE+COPY, même conversion que core.ballot pour le
	// Sénat et l'Europe (internal/senat/senat.go, internal/europe/europe.go) :
	// un DELETE+COPY payait le prix des triggers RI pour l'INTÉGRALITÉ des
	// 1,27M bulletins de l'Assemblée à chaque renormalisation, changement ou
	// non — possible ici parce que core.scrutin.id est déjà stable pour
	// l'Assemblée (copyScrutins upserte sans DELETE préalable, contrairement
	// à l'ancien core.texte/core.dossier — voir Normalize). ballot_an, une vue
	// scopée plutôt que core.ballot directement : même raison qu'ailleurs,
	// éviter de faire visiter à Postgres les bulletins Sénat/Europe pour rien.
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `
		CREATE TEMP TABLE tmp_ballot_an (
			scrutin_id bigint, person_id bigint, organization_id bigint,
			position core.vote_position, par_delegation boolean,
			position_rectifiee core.vote_position, rectifiee_le date
		) ON COMMIT DROP;
		CREATE OR REPLACE TEMPORARY VIEW ballot_an AS
		  SELECT * FROM core.ballot
		   WHERE scrutin_id IN (SELECT id FROM core.scrutin WHERE institution = 'ASSEMBLEE_NATIONALE')
		  WITH LOCAL CHECK OPTION`); err != nil {
		return 0, 0, err
	}
	if _, err := tx.CopyFrom(ctx,
		pgx.Identifier{"tmp_ballot_an"},
		[]string{"scrutin_id", "person_id", "organization_id", "position",
			"par_delegation", "position_rectifiee", "rectifiee_le"},
		pgx.CopyFromSlice(len(ballots), func(i int) ([]any, error) {
			b := ballots[i]
			var rect, date any
			if b.corrected != nil {
				rect = *b.corrected
				date = "1970-01-01" // date de mise au point non publiée dans ce flux
			}
			var org any
			if b.orgID != nil {
				org = *b.orgID
			}
			return []any{b.scrutinID, b.personID, org, b.position, b.delegation, rect, date}, nil
		})); err != nil {
		return 0, 0, err
	}
	var n int64
	err = bulkload.WithoutFKConstraints(ctx, tx, "core.ballot", func() error {
		_, err := tx.Exec(ctx, `
			MERGE INTO ballot_an AS tgt
			USING tmp_ballot_an AS src
			ON tgt.scrutin_id = src.scrutin_id AND tgt.person_id = src.person_id
			WHEN MATCHED AND (tgt.organization_id, tgt.position, tgt.par_delegation,
			                   tgt.position_rectifiee, tgt.rectifiee_le)
			                  IS DISTINCT FROM
			                  (src.organization_id, src.position, src.par_delegation,
			                   src.position_rectifiee, src.rectifiee_le) THEN
			    UPDATE SET organization_id = src.organization_id, position = src.position,
			               par_delegation = src.par_delegation,
			               position_rectifiee = src.position_rectifiee, rectifiee_le = src.rectifiee_le
			WHEN NOT MATCHED BY TARGET THEN
			    INSERT (scrutin_id, person_id, organization_id, position,
			            par_delegation, position_rectifiee, rectifiee_le)
			    VALUES (src.scrutin_id, src.person_id, src.organization_id, src.position,
			            src.par_delegation, src.position_rectifiee, src.rectifiee_le)
			WHEN NOT MATCHED BY SOURCE THEN DELETE`)
		return err
	})
	if err != nil {
		return 0, 0, err
	}
	if err := tx.QueryRow(ctx, `
		SELECT count(*) FROM core.ballot b JOIN core.scrutin s ON s.id = b.scrutin_id
		 WHERE s.institution = 'ASSEMBLEE_NATIONALE'`).Scan(&n); err != nil {
		return 0, 0, err
	}
	if err := recordWatermark(ctx, tx, watermarkScrutins, count, highWater); err != nil {
		return 0, 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, 0, err
	}
	return nScrutins, int(n), nil
}

// scrutinRow : une ligne prête pour tmp_scrutin (copyScrutins).
type scrutinRow struct {
	uid, slug, numero, date, gran, objet, typeVote, resultat string
	votants, pour, contre, abstentions                       int
	legID                                                    int64
}

// legislaturesAN lists the legislatures whose ballots are loaded, with their
// span: the 15th from 21 June 2017, the 16th from 22 June 2022, the 17th from
// 7 July 2024 (after the snap election of 30 June and 7 July 2024). These are
// reading bounds for the ballots, not a statement about the mandate of each
// member.
var legislaturesAN = []struct {
	numero         int
	debut, finExcl string // empty finExcl: legislature in progress
}{
	{15, "2017-06-21", "2022-06-22"},
	{16, "2022-06-22", "2024-06-10"},
	{17, "2024-07-07", ""},
}

// ensureLegislatures creates the core.legislature rows of the Assembly and
// returns their ids by number ("15", "16", "17").
func ensureLegislatures(ctx context.Context, pool *pgxpool.Pool) (map[string]int64, error) {
	ids := map[string]int64{}
	for _, l := range legislaturesAN {
		var id int64
		var err error
		if l.finExcl == "" {
			err = pool.QueryRow(ctx, `
				INSERT INTO core.legislature (institution, numero, validity)
				VALUES ('ASSEMBLEE_NATIONALE', $1, daterange($2::date, NULL))
				ON CONFLICT (institution, numero) DO UPDATE SET numero = EXCLUDED.numero
				RETURNING id`, l.numero, l.debut).Scan(&id)
		} else {
			err = pool.QueryRow(ctx, `
				INSERT INTO core.legislature (institution, numero, validity)
				VALUES ('ASSEMBLEE_NATIONALE', $1, daterange($2::date, $3::date))
				ON CONFLICT (institution, numero) DO UPDATE SET numero = EXCLUDED.numero
				RETURNING id`, l.numero, l.debut, l.finExcl).Scan(&id)
		}
		if err != nil {
			return nil, err
		}
		ids[strconv.Itoa(l.numero)] = id
	}
	return ids, nil
}

// copyScrutins upserte tous les scrutins d'un coup — une table temporaire,
// une copie, un WITH...INSERT...RETURNING joint sur cette même table pour
// retrouver l'id attribué à chaque source_uid, exactement le patron déjà
// suivi par normalizeBodies (internal/an/normalize.go) pour la même raison.
func copyScrutins(ctx context.Context, pool *pgxpool.Pool, batch []scrutinRow) (map[string]int64, error) {
	if len(batch) == 0 {
		return map[string]int64{}, nil
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		CREATE TEMP TABLE tmp_scrutin (
			uid text, slug text, numero text, date_seance text, gran text, objet text,
			type_vote text, resultat text, votants int, pour int, contre int, abstentions int,
			leg_id bigint
		) ON COMMIT DROP`); err != nil {
		return nil, err
	}
	rows := make([][]any, len(batch))
	for i, l := range batch {
		rows[i] = []any{l.uid, l.slug, l.numero, l.date, l.gran, l.objet, l.typeVote,
			nullable(l.resultat), l.votants, l.pour, l.contre, l.abstentions, l.legID}
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"tmp_scrutin"},
		[]string{"uid", "slug", "numero", "date_seance", "gran", "objet", "type_vote",
			"resultat", "votants", "pour", "contre", "abstentions", "leg_id"},
		pgx.CopyFromRows(rows)); err != nil {
		return nil, err
	}
	res, err := tx.Query(ctx, `
		WITH upsert AS (
			INSERT INTO core.scrutin
			  (slug, institution, legislature_id, source_uid, numero, date_seance,
			   granularite, objet, type_vote, resultat, nb_votants, nb_pour, nb_contre, nb_abstentions)
			SELECT slug, 'ASSEMBLEE_NATIONALE'::core.institution, leg_id, uid, numero, date_seance::date,
			       gran::core.scrutin_granularite, objet, type_vote, resultat, votants, pour, contre, abstentions
			  FROM tmp_scrutin
			ON CONFLICT (institution, source_uid) DO UPDATE SET objet = EXCLUDED.objet
			RETURNING id, source_uid
		)
		SELECT source_uid, id FROM upsert`)
	if err != nil {
		return nil, fmt.Errorf("scrutins : %w", err)
	}
	sidByUID := map[string]int64{}
	for res.Next() {
		var uid string
		var id int64
		if err := res.Scan(&uid, &id); err != nil {
			res.Close()
			return nil, err
		}
		sidByUID[uid] = id
	}
	res.Close()
	if err := res.Err(); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return sidByUID, nil
}

func insertGroupBallot(ctx context.Context, pool *pgxpool.Pool, sid int64,
	g groupVote, orgByUID map[string]int64) error {
	orgID, ok := orgByUID[g.BodyRef.String()]
	if !ok {
		return nil
	}
	pos := map[string]string{
		"pour": "FOR", "contre": "AGAINST", "abstention": "ABSTAIN",
	}[strings.ToLower(g.Vote.MajorityPosition.String())]
	if pos == "" {
		pos = "NON_VOTING"
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO core.ballot_group
		  (scrutin_id, organization_id, position, nb_pour, nb_contre, nb_abstentions)
		VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT DO NOTHING`,
		sid, orgID, pos,
		g.Vote.VoteTally["pour"].Int(),
		g.Vote.VoteTally["contre"].Int(),
		g.Vote.VoteTally["abstentions"].Int())
	return err
}
