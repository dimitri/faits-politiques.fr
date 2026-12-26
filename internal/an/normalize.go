package an

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/faits-politiques/faits-politiques/internal/logs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// flexStr lit indifféremment une chaîne ou un nombre : l'open data de l'AN
// mélange les deux pour un même champ selon les fichiers.
type flexStr string

func (f *flexStr) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "null" || s == "" {
		*f = ""
		return nil
	}
	*f = flexStr(str(json.RawMessage(b)))
	return nil
}

func (f flexStr) String() string { return string(f) }
func (f flexStr) Int() int       { n, _ := strconv.Atoi(string(f)); return n }

// ---------------------------------------------------------------- organes

type body struct {
	UID               flexStr `json:"uid"`
	CodeType          flexStr `json:"codeType"`
	Libelle           flexStr `json:"libelle"`
	LibelleAbrege     flexStr `json:"libelleAbrege"`
	Legislature       flexStr `json:"legislature"`
	PositionPolitique flexStr `json:"positionPolitique"`
	Couleur           flexStr `json:"couleurAssociee"`
	ViMoDe            struct {
		DateDebut flexStr `json:"dateDebut"`
		DateFin   flexStr `json:"dateFin"`
	} `json:"viMoDe"`
}

// Seuls les organes qui sont des organisations politiques au sens du modèle
// deviennent des core.organization. Les commissions, missions et groupes
// d'études sont des organes de travail, pas des organisations politiques.
// Le type d'organe publié par l'Assemblée, traduit vers la nature
// d'organisation du modèle. Les organes absents de cette table ne deviennent
// pas des organisations : ASSEMBLEE, SENAT et PRESREP sont des institutions,
// et les mandats qui s'y rapportent sont des mandats, pas des adhésions.
var bodyKind = map[string]string{
	"GP":           "PARLIAMENTARY_GROUP",
	"GROUPESENAT":  "PARLIAMENTARY_GROUP",
	"PARPOL":       "PARTY",
	"GOUVERNEMENT": "GOVERNMENT",
	"MINISTERE":    "GOVERNMENT",

	// Les commissions, au sens strict.
	"COMPER":     "COMMITTEE",
	"COMNL":      "COMMITTEE",
	"CMP":        "COMMITTEE",
	"COMSENAT":   "COMMITTEE",
	"COMSPSENAT": "COMMITTEE",

	// Tout le reste des organes parlementaires. Ils ne sont pas des
	// commissions et les ranger comme telles serait faux ; leur code d'origine
	// est conservé dans organ_type, qui les distingue sans les regrouper.
	"DELEG":       "PARLIAMENTARY_BODY",
	"DELEGSENAT":  "PARLIAMENTARY_BODY",
	"DELEGBUREAU": "PARLIAMENTARY_BODY",
	"MISINFO":     "PARLIAMENTARY_BODY",
	"MISINFOPRE":  "PARLIAMENTARY_BODY",
	"MISINFOCOM":  "PARLIAMENTARY_BODY",
	"CNPE":        "PARLIAMENTARY_BODY",
	"CNPS":        "PARLIAMENTARY_BODY",
	"GE":          "PARLIAMENTARY_BODY",
	"GEVI":        "PARLIAMENTARY_BODY",
	"GA":          "PARLIAMENTARY_BODY",
	"ORGEXTPARL":  "PARLIAMENTARY_BODY",
	"BUREAU":      "PARLIAMENTARY_BODY",
	"API":         "PARLIAMENTARY_BODY",
	"OFFPAR":      "PARLIAMENTARY_BODY",
	"CJR":         "PARLIAMENTARY_BODY",
	"CONFPT":      "PARLIAMENTARY_BODY",
}

// bodyLabels retourne le libellé de chaque organe, quel que soit son type :
// un ministère n'est pas une organisation politique au sens du modèle, mais son
// intitulé est nécessaire pour qualifier un mandat ministériel.
func bodyLabels(ctx context.Context, pool *pgxpool.Pool) (map[string]string, error) {
	rows, err := pool.Query(ctx,
		`SELECT DISTINCT ON (natural_key) natural_key, payload->>'libelle'
		   FROM raw.record WHERE record_type = 'an.organe'
		   ORDER BY natural_key, extracted_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var uid string
		var lib *string
		if err := rows.Scan(&uid, &lib); err != nil {
			return nil, err
		}
		if lib != nil {
			out[uid] = *lib
		}
	}
	return out, rows.Err()
}

// watermarkBodies identifie, dans core.ingest_watermark, l'état de
// raw.record que la remise à zéro de core.organization a déjà pris en
// compte — voir rawWatermark et Normalize.
const watermarkBodies = "an-organe"

func normalizeBodies(ctx context.Context, pool *pgxpool.Pool) (map[string]int64, error) {
	rows, err := pool.Query(ctx,
		`SELECT DISTINCT ON (natural_key) payload FROM raw.record
		  WHERE record_type = 'an.organe'
		  ORDER BY natural_key, extracted_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type item struct {
		o    body
		kind string
	}
	// seenUID : DISTINCT ON (natural_key) ne déduplique que par natural_key,
	// pas par UID d'organe — deux natural_key distincts (une resucée
	// d'archive, une page différente du même export...) peuvent décrire la
	// MÊME organisation. Non dédupliqué ici, le MÊME uid atteignait deux
	// fois slugUniqueBase plus bas : la seconde occurrence, trouvant son
	// slug de base déjà pris par la première, retombait sur son repli
	// UID+compteur (« rassemblement-national-17-po845401-14 ») — un doublon
	// d'organisation, jamais vu localement (jamais deux natural_key pour le
	// même organe dans un premier chargement), reproduit sur dev-runner où
	// l'archive raw/ accumule plusieurs nuits. ORDER BY ... extracted_at
	// DESC ci-dessus : la première occurrence rencontrée par uid est déjà
	// la plus récente, donc celle à garder.
	seenUID := map[string]bool{}
	var items []item
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var o body
		if err := json.Unmarshal(raw, &o); err != nil {
			continue
		}
		if seenUID[o.UID.String()] {
			continue
		}
		if k, ok := bodyKind[o.CodeType.String()]; ok {
			seenUID[o.UID.String()] = true
			items = append(items, item{o: o, kind: k})
		}
	}
	rows.Close()

	// Le slug une fois choisi en Go (seenSlug ci-dessous a besoin de voir les
	// slugs déjà attribués dans CET ordre, avant toute écriture), une seule
	// table temporaire porte les organisations candidates et un seul
	// INSERT ... SELECT les écrit — aucune contrainte d'exclusion ici (slug
	// est une simple clé unique), donc aucune dépendance à l'ordre
	// contrairement à applyMandate/copyMandates plus bas.
	type bodyRow struct {
		uid, slug, kind, nom, abrege, debut, fin, organType string
	}
	seenSlug := map[string]bool{}
	if err := seedExistingOrganizationSlugs(ctx, pool, seenSlug); err != nil {
		return nil, err
	}
	bodyRows := make([]bodyRow, 0, len(items))
	for _, it := range items {
		base := slugify(it.o.Libelle.String())
		if base == "" {
			base = strings.ToLower(it.o.UID.String())
		}
		if it.kind == "PARLIAMENTARY_GROUP" && it.o.Legislature != "" {
			base = base + "-" + it.o.Legislature.String()
		}
		slug := slugUniqueBase(seenSlug, "", base, it.o.UID.String())
		bodyRows = append(bodyRows, bodyRow{
			uid: it.o.UID.String(), slug: slug, kind: it.kind, nom: it.o.Libelle.String(),
			abrege: it.o.LibelleAbrege.String(), debut: it.o.ViMoDe.DateDebut.String(),
			fin: it.o.ViMoDe.DateFin.String(), organType: it.o.CodeType.String(),
		})
	}
	if len(bodyRows) == 0 {
		return map[string]int64{}, nil
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		CREATE TEMP TABLE tmp_organe (
			uid text, slug text, kind text, nom text, abrege text,
			debut text, fin text, organ_type text
		) ON COMMIT DROP`); err != nil {
		return nil, err
	}
	bodyCopy := make([][]any, len(bodyRows))
	for i, l := range bodyRows {
		bodyCopy[i] = []any{l.uid, l.slug, l.kind, l.nom, nullable(l.abrege), nullable(l.debut), nullable(l.fin), l.organType}
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"tmp_organe"},
		[]string{"uid", "slug", "kind", "nom", "abrege", "debut", "fin", "organ_type"},
		pgx.CopyFromRows(bodyCopy)); err != nil {
		return nil, err
	}
	// MERGE plutôt qu'un upsert simple : core.organization.id doit rester
	// stable pour l'Assemblée d'un run à l'autre — un id qui change à
	// chaque renormalisation cassait déjà tout ce qui le référence
	// durablement (core.amendement_attribution.organization_id, entre
	// autres, depuis que core.amendement lui-même a arrêté d'être détruit
	// à chaque passage : voir plus bas, la remise à zéro conditionnelle qui
	// disparaît). organization_an, une vue scopée aux organisations
	// portant un identifiant AN_ORGANE — SANS WITH CHECK OPTION,
	// volontairement : une organisation qui vient d'être insérée ne porte
	// pas encore cet identifiant (il est ajouté juste après, dans la même
	// transaction), la contrainte de la vue rejetterait donc l'INSERT lui-
	// même si elle était présente.
	if _, err := tx.Exec(ctx, `
		CREATE OR REPLACE TEMPORARY VIEW organization_an AS
		  SELECT * FROM core.organization o
		   WHERE EXISTS (SELECT 1 FROM core.organization_identifier i
		                  WHERE i.organization_id = o.id AND i.scheme = 'AN_ORGANE')`); err != nil {
		return nil, err
	}
	// PAS de RETURNING ici pour construire byUID : un MERGE ne renvoie RIEN
	// pour une ligne MATCHED dont aucun WHEN ne s'est déclenché (le cas
	// courant — la plupart des organisations sont identiques d'un run à
	// l'autre) — RETURNING serait alors sparse, alors que byUID doit
	// couvrir CHAQUE organisation du payload courant, changée ou non :
	// tout ce qui suit (mandats, affiliations, scrutins, dossiers) résout
	// ses organisations par ce uid. La sélection séparée plus bas, sur
	// organization_an déjà à jour, ne dépend d'aucun WHEN et couvre donc
	// systématiquement tout tmp_organe.
	// PAS de WHEN NOT MATCHED BY SOURCE THEN DELETE ici, à la différence de
	// la quasi-totalité des autres MERGE de ce dépôt : une organisation de
	// l'Assemblée (groupe, commission, délégation...) est référencée
	// DURABLEMENT par des faits historiques qui ne disparaissent jamais eux-
	// mêmes (core.amendement_attribution, core.ballot, core.affiliation,
	// core.texte_author... une quinzaine de tables au total, voir les FK sur
	// core.organization). Reproduit deux fois en CI, sur dev-runner où le
	// conteneur Postgres de build-full persiste d'une exécution à l'autre
	// (docker-compose.yml, volume fp_pgdata_debian) : une organisation
	// absente du payload AN courant — pagination incomplète, export amont
	// qui a glissé, etc. — mais déjà référencée par des lignes d'un run
	// précédent faisait échouer le DELETE sur la contrainte de clé
	// étrangère (« violates foreign key constraint
	// amendement_attribution_organization_id_fkey »), qui abandonnait alors
	// la transaction ENTIÈRE plutôt que de sauter la seule organisation
	// concernée. Une organisation qui sort du payload reste donc en base
	// avec son dernier état connu — exact tant qu'elle a existé, jamais une
	// donnée fausse — plutôt que de risquer de casser l'ingestion pour
	// protéger une suppression dont ce dépôt n'a jamais eu besoin.
	// ON tgt.id = (... AN_ORGANE ...), PAS tgt.slug = src.slug : le slug est
	// DÉRIVÉ du libellé AN (slugify(Libelle) + numéro de législature), donc
	// rejoue différemment si le libellé change le moindrement, ou si
	// slugUniqueBase retombe sur son repli uid+compteur en cas de collision
	// (voir seenUID ci-dessus) — alors que l'uid AN, lui, identifie
	// l'organe de façon stable. Le faire correspondre par SON identifiant
	// déjà posé (organization_an, la vue scopée AN_ORGANE) empêche qu'une
	// organisation déjà connue reparte comme neuve sous un slug légèrement
	// différent : exactement le doublon constaté en CI (4411
	// rassemblement-national-17 vs 81252
	// rassemblement-national-17-po845401-14, le même PO845401). Le slug
	// stocké n'est jamais réécrit sur un MATCHED : une fois choisi, il
	// reste l'adresse publique de l'organisation.
	if _, err := tx.Exec(ctx, `
		MERGE INTO organization_an AS tgt
		USING tmp_organe AS src
		ON tgt.id = (SELECT i.organization_id FROM core.organization_identifier i
		              WHERE i.scheme = 'AN_ORGANE' AND i.value = src.uid)
		WHEN MATCHED AND (tgt.name, tgt.organ_type) IS DISTINCT FROM (src.nom, src.organ_type) THEN
		    UPDATE SET name = src.nom, organ_type = src.organ_type
		WHEN NOT MATCHED BY TARGET THEN
		    INSERT (slug, kind, name, short_name, validity, organ_type)
		    VALUES (src.slug, src.kind::core.organization_kind, src.nom, src.abrege,
		            daterange(src.debut::date, src.fin::date), src.organ_type)`); err != nil {
		return nil, fmt.Errorf("organisations : %w", err)
	}
	// Même raison que le MERGE ci-dessus : résoudre byUID par l'identifiant
	// déjà posé plutôt que par le slug, pour ne pas retomber dans le même
	// doublon une seconde fois ici. coalesce vers la jointure par slug sur
	// core.organization (pas organization_an, toujours pour la même raison
	// qu'avant cette réécriture : une ligne qui vient d'être INSÉRÉE par le
	// MERGE ne porte pas encore son identifiant AN_ORGANE, ajouté juste
	// après dans cette même transaction) : une organisation déjà connue se
	// résout par son identifiant stable, une organisation neuve — qui n'a
	// encore ni identifiant ni, sur une base vide, de ligne antérieure à
	// retrouver — par le slug qu'on vient de lui donner.
	res, err := tx.Query(ctx, `
		SELECT t.uid, coalesce(ident.organization_id, o.id) AS id
		  FROM tmp_organe t
		  LEFT JOIN core.organization_identifier ident
		    ON ident.scheme = 'AN_ORGANE' AND ident.value = t.uid
		  LEFT JOIN core.organization o ON o.slug = t.slug`)
	if err != nil {
		return nil, fmt.Errorf("organisations : %w", err)
	}
	byUID := map[string]int64{}
	for res.Next() {
		var uid string
		var id int64
		if err := res.Scan(&uid, &id); err != nil {
			res.Close()
			return nil, err
		}
		byUID[uid] = id
	}
	res.Close()
	if err := res.Err(); err != nil {
		return nil, err
	}

	idRows := make([][]any, 0, len(bodyRows))
	for _, l := range bodyRows {
		if id, ok := byUID[l.uid]; ok {
			idRows = append(idRows, []any{id, l.uid})
		}
	}
	if _, err := tx.Exec(ctx, `
		CREATE TEMP TABLE tmp_organe_id (organization_id bigint, uid text) ON COMMIT DROP`); err != nil {
		return nil, err
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"tmp_organe_id"},
		[]string{"organization_id", "uid"}, pgx.CopyFromRows(idRows)); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO core.organization_identifier (organization_id, scheme, value)
		SELECT organization_id, 'AN_ORGANE', uid FROM tmp_organe_id
		ON CONFLICT (scheme, value) DO NOTHING`); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return byUID, nil
}

// ---------------------------------------------------------------- actors

type actor struct {
	UID         flexStr `json:"uid"`
	URIHatvp    flexStr `json:"uri_hatvp"`
	CivilStatus struct {
		Identity struct {
			Civ    flexStr `json:"civ"`
			Prenom flexStr `json:"prenom"`
			Nom    flexStr `json:"nom"`
		} `json:"ident"`
		BirthInfo struct {
			BirthDate flexStr `json:"dateNais"`
		} `json:"infoNaissance"`
	} `json:"etatCivil"`
	Mandates struct {
		Mandate json.RawMessage `json:"mandat"`
	} `json:"mandats"`
}

type mandate struct {
	UID         flexStr `json:"uid"`
	ActorRef    flexStr `json:"acteurRef"`
	Legislature flexStr `json:"legislature"`
	BodyType    flexStr `json:"typeOrgane"`
	DateDebut   flexStr `json:"dateDebut"`
	DateFin     flexStr `json:"dateFin"`
	Bodies      struct {
		BodyRef json.RawMessage `json:"organeRef"`
	} `json:"organes"`
	Election struct {
		Lieu struct {
			Departement flexStr `json:"departement"`
			NumCirco    flexStr `json:"numCirco"`
		} `json:"lieu"`
	} `json:"election"`
	InfosQualite struct {
		LibQualite flexStr `json:"libQualite"`
	} `json:"infosQualite"`
}

// actorRow : une ligne prête pour tmp_acteur (normalizeActors).
// canonicalRn pointe vers elle-même par défaut ; seule la résolution des
// homonymes en base (voir plus bas) le réécrit, pour les lignes qui doivent
// fusionner sur une même personne nouvellement créée.
type actorRow struct {
	rn, canonicalRn                          int
	uid, slug, nom, prenom, naissance, hatvp string
}

func normalizeActors(ctx context.Context, pool *pgxpool.Pool) (map[string]int64, error) {
	rows, err := pool.Query(ctx,
		`SELECT DISTINCT ON (natural_key) payload FROM raw.record
		  WHERE record_type = 'an.acteur'
		  ORDER BY natural_key, extracted_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	var actors []actor
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var a actor
		if err := json.Unmarshal(raw, &a); err != nil || a.UID == "" {
			continue
		}
		actors = append(actors, a)
	}
	rows.Close()

	// Resolution des homonymes AVANT insertion : un slug est un permalien
	// public, il ne doit jamais changer parce qu'un homonyme est arrive apres.
	count := map[string]int{}
	for _, a := range actors {
		count[slugify(a.CivilStatus.Identity.Prenom.String(), a.CivilStatus.Identity.Nom.String())]++
	}

	actorRows := make([]actorRow, 0, len(actors))
	for i, a := range actors {
		base := slugify(a.CivilStatus.Identity.Prenom.String(), a.CivilStatus.Identity.Nom.String())
		slug := base
		if base == "" || count[base] > 1 {
			slug = strings.Trim(base+"-"+strings.ToLower(a.UID.String()), "-")
		}
		actorRows = append(actorRows, actorRow{
			rn: i, canonicalRn: i, uid: a.UID.String(), slug: slug,
			nom: a.CivilStatus.Identity.Nom.String(), prenom: a.CivilStatus.Identity.Prenom.String(),
			naissance: strings.TrimSpace(a.CivilStatus.BirthInfo.BirthDate.String()),
			hatvp:     hatvpRef(a.URIHatvp.String()),
		})
	}
	if len(actorRows) == 0 {
		return map[string]int64{}, nil
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		CREATE TEMP TABLE tmp_acteur (
			rn int, canonical_rn int, uid text, slug text, nom text, prenom text,
			naissance text, hatvp text, pid bigint
		) ON COMMIT DROP`); err != nil {
		return nil, err
	}
	actorCopy := make([][]any, len(actorRows))
	for i, l := range actorRows {
		actorCopy[i] = []any{l.rn, l.canonicalRn, l.uid, l.slug, l.nom, l.prenom, l.naissance, l.hatvp}
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"tmp_acteur"},
		[]string{"rn", "canonical_rn", "uid", "slug", "nom", "prenom", "naissance", "hatvp"},
		pgx.CopyFromRows(actorCopy)); err != nil {
		return nil, err
	}

	// Trois chemins de rapprochement, du plus sûr au moins sûr, et jamais de
	// création si un des deux premiers aboutit :
	//   1. l'identifiant de l'Assemblée, s'il est déjà connu ;
	//   2. le triplet exact (nom, prénom, date de naissance), qui rattrape
	//      une personne créée d'abord par le RNE — sans lui, un député par
	//      ailleurs conseiller municipal existerait en double ;
	//   3. le slug, qui est un permalien public et ne doit jamais changer.
	// Un seul aller-retour pour les 3 000+ acteurs plutôt qu'un par acteur :
	// COALESCE des deux sous-requêtes reproduit exactement la même priorité
	// que trouverPersonne, dans une seule INSERT...SELECT.
	if _, err := tx.Exec(ctx, `
		UPDATE tmp_acteur t SET pid = coalesce(
			(SELECT pi.person_id FROM core.person_identifier pi
			  WHERE pi.scheme = 'AN_ACTEUR' AND pi.value = t.uid),
			(SELECT p.id FROM core.person p
			  WHERE t.naissance <> ''
			    AND p.birth_date = t.naissance::date
			    AND core.f_unaccent(lower(p.family_name)) = core.f_unaccent(lower(t.nom))
			    AND core.f_unaccent(lower(p.given_name))  = core.f_unaccent(lower(t.prenom))
			  ORDER BY p.id LIMIT 1))`); err != nil {
		return nil, fmt.Errorf("rapprochement des acteurs : %w", err)
	}

	// Sans base pré-existante à rattraper, deux acteurs du MÊME lot peuvent
	// partager le triplet (nom, prénom, naissance) sans qu'aucune personne ne
	// les précède encore — le cas que la boucle ligne à ligne résolvait en
	// relisant sa PROPRE écriture pour le second acteur. Ici, aucune ligne
	// n'a encore été écrite quand les deux sont résolues : sans ce
	// regroupement explicite, elles créeraient chacune leur propre personne
	// plutôt que de fusionner sur une seule, une régression d'identité que
	// ce projet traite comme une faute, pas un détail.
	if _, err := tx.Exec(ctx, `
		WITH doublons AS (
			SELECT core.f_unaccent(lower(nom)) fn, core.f_unaccent(lower(prenom)) gn,
			       naissance, min(rn) AS canon
			  FROM tmp_acteur
			 WHERE pid IS NULL AND naissance <> ''
			 GROUP BY 1, 2, 3
			HAVING count(*) > 1
		)
		UPDATE tmp_acteur t SET canonical_rn = d.canon
		  FROM doublons d
		 WHERE t.pid IS NULL AND t.naissance <> ''
		   AND core.f_unaccent(lower(t.nom)) = d.fn
		   AND core.f_unaccent(lower(t.prenom)) = d.gn
		   AND t.naissance = d.naissance`); err != nil {
		return nil, fmt.Errorf("fusion des homonymes du même lot : %w", err)
	}

	// Une seule personne créée par groupe (canonical_rn), pas une par ligne :
	// les autres membres du groupe reçoivent le même id juste après. RETURNING
	// ne peut rendre que des colonnes de core.person — rn n'en est pas une —
	// donc le rattachement se fait par slug, unique dans tout le lot (voir la
	// résolution des homonymes plus haut), jamais par rn directement.
	if _, err := tx.Exec(ctx, `
		WITH ins AS (
			INSERT INTO core.person (slug, family_name, given_name, birth_date)
			SELECT slug, nom, prenom, nullif(naissance, '')::date
			  FROM tmp_acteur WHERE pid IS NULL AND rn = canonical_rn
			ON CONFLICT (slug) DO UPDATE SET family_name = EXCLUDED.family_name
			RETURNING id, slug
		)
		UPDATE tmp_acteur t SET pid = ins.id
		  FROM ins, tmp_acteur canon
		 WHERE canon.rn = t.canonical_rn AND canon.slug = ins.slug AND t.pid IS NULL`); err != nil {
		return nil, fmt.Errorf("création des personnes : %w", err)
	}

	// Personnes déjà connues (par identifiant ou par triplet) : leur fiche
	// est mise à jour avec ce que CET acteur publie, comme le faisait la
	// boucle ligne à ligne pour chaque acteur rencontré.
	if _, err := tx.Exec(ctx, `
		UPDATE core.person p SET family_name = t.nom, given_name = t.prenom,
		       birth_date = coalesce(nullif(t.naissance, '')::date, p.birth_date)
		  FROM tmp_acteur t WHERE t.pid = p.id`); err != nil {
		return nil, fmt.Errorf("mise à jour des personnes : %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO core.person_identifier (person_id, scheme, value)
		SELECT pid, 'AN_ACTEUR', uid FROM tmp_acteur
		ON CONFLICT (scheme, value) DO NOTHING`); err != nil {
		return nil, fmt.Errorf("identifiants AN_ACTEUR : %w", err)
	}
	// L'identifiant HATVP est publié dans le fichier acteurs : une ligne de
	// crosswalk gratuite (docs/perimetre.md §4.5).
	if _, err := tx.Exec(ctx, `
		INSERT INTO core.person_identifier (person_id, scheme, value)
		SELECT pid, 'HATVP', hatvp FROM tmp_acteur WHERE hatvp <> ''
		ON CONFLICT (scheme, value) DO NOTHING`); err != nil {
		return nil, fmt.Errorf("identifiants HATVP : %w", err)
	}

	res, err := tx.Query(ctx, `SELECT uid, pid FROM tmp_acteur`)
	if err != nil {
		return nil, err
	}
	byUID := make(map[string]int64, len(actorRows))
	for res.Next() {
		var uid string
		var pid int64
		if err := res.Scan(&uid, &pid); err != nil {
			res.Close()
			return nil, err
		}
		byUID[uid] = pid
	}
	res.Close()
	if err := res.Err(); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return byUID, nil
}

// normalizeMandates lit les mandats aux DEUX endroits où l'Assemblée les publie.
//
// AMO50 les publie comme des objets autonomes, porteurs de acteurRef : c'était
// la seule lecture jusqu'ici, et elle paraissait la plus sûre — pas de
// dépendance à une sérialisation imbriquée. Elle était surtout la plus pauvre.
// AMO50 est le fichier « divisé », qui omet les députés partis en cours de
// législature : 1 258 mandats de député pour 577 personnes, soit exactement la
// promotion en exercice.
//
// AMO30, le fichier « tous acteurs », porte les mêmes mandats DANS chaque
// acteur, sous `mandats.mandat` — et il en porte 3 952, pour 2 120 personnes,
// remontant au 19 juin 2002. C'est trois fois plus de mandats et près de quatre
// fois plus de députés. La structure imbriquée qu'on avait voulu éviter était
// l'endroit où se trouvait l'histoire.
//
// Les deux sources sont lues et réunies sur l'identifiant du mandat (`uid`) :
// aucun rapprochement approximatif, et aucun doublon.
func normalizeMandates(ctx context.Context, pool *pgxpool.Pool,
	personByUID, orgByUID map[string]int64, labels map[string]string) (int, error) {

	rows, err := pool.Query(ctx,
		// L'Assemblée publie une archive « historique » par législature, et
		// celle d'une législature close est figée : elle laisse ouverts les
		// mandats en cours au jour de sa dissolution. La version d'un acteur
		// est donc celle de l'archive de la législature la plus récente qui le
		// contient, et seulement ensuite la dernière extraite.
		`WITH legislatures AS (
		   SELECT document_id,
		          max(substring(url FROM '/repository/([0-9]+)/')::int) AS numero
		     FROM raw.retrieval
		    WHERE url LIKE '%assemblee-nationale.fr%/repository/%/amo/%'
		    GROUP BY document_id
		 ), acteurs AS (
		   SELECT DISTINCT ON (r.natural_key) r.payload
		     FROM raw.record r LEFT JOIN legislatures l USING (document_id)
		    WHERE r.record_type = 'an.acteur'
		    ORDER BY r.natural_key, l.numero DESC NULLS LAST, r.extracted_at DESC, r.id DESC
		 )
		 SELECT payload FROM (
		   SELECT DISTINCT ON (r.natural_key) r.payload
		     FROM raw.record r LEFT JOIN legislatures l USING (document_id)
		    WHERE r.record_type = 'an.mandat'
		    ORDER BY r.natural_key, l.numero DESC NULLS LAST, r.extracted_at DESC, r.id DESC
		 ) autonomes
		 UNION ALL
		 -- Cinq acteurs n'ont qu'un mandat, et le JSON le sérialise alors comme
		 -- un objet et non comme un tableau. Les ignorer perdrait cinq
		 -- carrières sans le dire.
		 SELECT jsonb_array_elements(payload #> '{mandats,mandat}') FROM acteurs
		  WHERE jsonb_typeof(payload #> '{mandats,mandat}') = 'array'
		 UNION ALL
		 SELECT payload #> '{mandats,mandat}' FROM acteurs
		  WHERE jsonb_typeof(payload #> '{mandats,mandat}') = 'object'`)
	if err != nil {
		return 0, err
	}
	var mandates []mandate
	seen := map[string]bool{}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return 0, err
		}
		var m mandate
		if err := json.Unmarshal(raw, &m); err != nil {
			continue
		}
		if u := m.UID.String(); u != "" {
			if seen[u] {
				continue
			}
			seen[u] = true
		}
		mandates = append(mandates, m)
	}
	rows.Close()

	// Les plus anciens d'abord : si la contrainte d'exclusion refuse un
	// chevauchement, c'est le mandat le plus ancien qui est conserve. Un refus
	// est une anomalie de source, signalee par l'absence, jamais comblee.
	sort.Slice(mandates, func(i, j int) bool {
		return mandateBefore(mandates[i], mandates[j])
	})

	ends := patchOverlaps(mandates, personByUID)

	// Deux lots, jamais une INSERT par mandat (jusqu'à plusieurs milliers
	// d'allers-retours sur une base distante) : chaque mandat est d'abord
	// classé en Go (même logique de branchement qu'avant, voir classifyMandate)
	// dans l'un des deux lots — core.mandate (député/ministre/sénateur) ou
	// core.affiliation (groupe, commission, parti déclaré) —, copiés chacun
	// dans une table temporaire, puis un SEUL INSERT ... SELECT par lot.
	// L'ordre du lot (le plus ancien d'abord, comme mandates est déjà trié)
	// est préservé par rn : Postgres traite les lignes d'un INSERT ... SELECT
	// ... ORDER BY dans cet ordre pour la résolution des contraintes
	// d'exclusion, exactement comme la boucle ligne à ligne qu'il remplace
	// (vérifié directement contre Postgres avant d'écrire ceci — voir la
	// session qui a introduit ce commentaire).
	var mandateBatch []mandateRow
	var affiliationBatch []affiliationRow
	for _, m := range mandates {
		pid, ok := personByUID[m.ActorRef.String()]
		if !ok {
			continue
		}
		lm, la := classifyMandate(pid, m, orgByUID, labels, ends[m.UID.String()])
		if lm != nil {
			lm.rn = len(mandateBatch)
			mandateBatch = append(mandateBatch, *lm)
		}
		if la != nil {
			la.rn = len(affiliationBatch)
			affiliationBatch = append(affiliationBatch, *la)
		}
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	nMandates, err := copyMandates(ctx, tx, mandateBatch)
	if err != nil {
		return 0, fmt.Errorf("mandats (core.mandate) : %w", err)
	}
	nAffiliations, err := copyAffiliations(ctx, tx, affiliationBatch)
	if err != nil {
		return 0, fmt.Errorf("appartenances (core.affiliation) : %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return nMandates + nAffiliations, nil
}

// mandateBefore ordonne les mandats par date de début, et départage sans
// dépendre de l'ordre de lecture : à même début, le mandat encore ouvert
// d'abord (il dit la situation présente), puis le plus court. La source publie
// par exemple deux mandats de député ouverts le 20 juin 2012 pour qui est
// entré au Gouvernement puis a repris son siège : le plus long, placé premier,
// échappait à patchOverlaps et faisait rejeter le mandat de 2017.
func mandateBefore(a, b mandate) bool {
	if x, y := a.DateDebut.String(), b.DateDebut.String(); x != y {
		return x < y
	}
	if x, y := a.DateFin.String(), b.DateFin.String(); x != y {
		return x == "" || (y != "" && x < y)
	}
	return a.UID.String() < b.UID.String()
}

// mandateRow/affiliationRow :une ligne prête pour la table temporaire de
// son lot — mêmes colonnes que l'INSERT qu'applyMandat faisait une par une
// avant ce lot, jamais recalculées.
type mandateRow struct {
	rn                                     int
	personID                               int64
	mandateType, institution, constituency string
	role, portefeuille                     string
	debut, fin                             string
}

type affiliationRow struct {
	rn                          int
	personID, organizationID    int64
	organizationKind, role, via string
	debut, fin                  string
}

// classifyMandate reprend exactement le branchement et les anomalies signalées
// par l'absence qu'applyMandat traitait ligne à ligne — seule la sortie
// change : une ligne pour l'un des deux lots plutôt qu'un INSERT immédiat.
// PRESREP et les organes/types inconnus renvoient (nil, nil) : ignorés, comme
// avant.
func classifyMandate(personID int64, m mandate, orgByUID map[string]int64,
	labels map[string]string, patchedEnd string) (*mandateRow, *affiliationRow) {
	debut := m.DateDebut.String()
	if debut == "" {
		return nil, nil // un mandat sans date de début n'est pas exploitable
	}
	brute := m.DateFin.String()
	if patchedEnd != "" {
		brute = patchedEnd
	}
	fin := brute
	if fin != "" && fin < debut {
		return nil, nil // anomalie de source : signalée par l'absence, jamais devinée
	}

	switch m.BodyType.String() {
	case "ASSEMBLEE":
		circo := strings.TrimSpace(m.Election.Lieu.Departement.String())
		if n := m.Election.Lieu.NumCirco.String(); n != "" {
			circo = strings.TrimSpace(circo + ", " + n + "e circonscription")
		}
		return &mandateRow{
			personID: personID, mandateType: "DEPUTE", institution: "ASSEMBLEE_NATIONALE",
			constituency: circo, role: m.InfosQualite.LibQualite.String(), debut: debut, fin: fin,
		}, nil

	case "MINISTERE":
		return &mandateRow{
			personID: personID, mandateType: "MINISTRE",
			role: m.InfosQualite.LibQualite.String(), portefeuille: labels[str(m.Bodies.BodyRef)],
			debut: debut, fin: fin,
		}, nil

	case "SENAT":
		return &mandateRow{
			personID: personID, mandateType: "SENATEUR", institution: "SENAT",
			role: m.InfosQualite.LibQualite.String(), debut: debut, fin: fin,
		}, nil

	case "PRESREP":
		// Ignoré volontairement : data/presidents.csv fait autorité sur les
		// présidences, avec les intérims et les dates de passation. Insérer
		// ici une seconde version, plus pauvre, ferait doublon.
		return nil, nil

	default:
		orgUID := str(m.Bodies.BodyRef)
		orgID, ok := orgByUID[orgUID]
		if !ok {
			return nil, nil
		}
		kind, ok := bodyKind[m.BodyType.String()]
		if !ok {
			return nil, nil
		}
		// D-009 : le canal de connaissance est stocké. L'appartenance à un
		// groupe, à une commission ou à une délégation est publiée par
		// l'assemblée ; le rattachement à un parti dans ce fichier est
		// déclaratif, et n'a pas la valeur du rattachement publié au Journal
		// officiel.
		via := "INSTITUTION"
		if kind == "PARTY" {
			via = "PARTY_DECLARATION"
		}
		return nil, &affiliationRow{
			personID: personID, organizationID: orgID, organizationKind: kind,
			role: m.InfosQualite.LibQualite.String(), via: via, debut: debut, fin: fin,
		}
	}
}

// copyMandates : une table temporaire, une copie, un INSERT ... SELECT —
// les contraintes d'exclusion de core.mandate (un DEPUTE/SENATEUR/MINISTRE
// ne peut pas chevaucher un autre mandat du même type pour la même
// personne) refusent un chevauchement exactement comme le ON CONFLICT DO
// NOTHING ligne à ligne qu'elles remplacent — ORDER BY rn préserve le
// « plus ancien d'abord » dont patchOverlaps/le tri de normalizeMandates dépendent.
func copyMandates(ctx context.Context, tx pgx.Tx, batch []mandateRow) (int, error) {
	if len(batch) == 0 {
		return 0, nil
	}
	if _, err := tx.Exec(ctx, `
		CREATE TEMP TABLE tmp_mandat (
			rn int, person_id bigint, mandate_type text, institution text,
			constituency text, role text, portefeuille text, debut text, fin text
		) ON COMMIT DROP`); err != nil {
		return 0, err
	}
	rows := make([][]any, len(batch))
	for i, l := range batch {
		rows[i] = []any{l.rn, l.personID, l.mandateType, nullable(l.institution),
			nullable(l.constituency), nullable(l.role), nullable(l.portefeuille),
			l.debut, nullable(l.fin)}
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"tmp_mandat"},
		[]string{"rn", "person_id", "mandate_type", "institution", "constituency",
			"role", "portefeuille", "debut", "fin"},
		pgx.CopyFromRows(rows)); err != nil {
		return 0, err
	}
	// Les mandats nationaux sans institution viennent du répertoire des élus,
	// qui ne comble que les trous : quand l'Assemblée couvre la période, le sien
	// s'efface au lieu de faire rejeter le mandat qui porte les dates.
	if _, err := tx.Exec(ctx, `
		DELETE FROM core.mandate m
		 USING tmp_mandat t
		 WHERE m.institution IS NULL
		   AND m.mandate_type IN ('DEPUTE','SENATEUR','DEPUTE_EUROPEEN')
		   AND m.person_id = t.person_id AND m.mandate_type = t.mandate_type::core.mandate_type
		   AND m.validity && daterange(t.debut::date, t.fin::date, '[]')`); err != nil {
		return 0, err
	}
	// Senate mandates of people the Senate connector also knows are not reset
	// before this insert. A row with the same start is replaced, so that an end
	// date published later is not rejected by the older open-ended row.
	if _, err := tx.Exec(ctx, `
		DELETE FROM core.mandate m
		 USING tmp_mandat t
		 WHERE t.mandate_type = 'SENATEUR' AND m.mandate_type = 'SENATEUR'
		   AND m.institution = 'SENAT' AND m.person_id = t.person_id
		   AND lower(m.validity) = t.debut::date`); err != nil {
		return 0, err
	}
	res, err := tx.Exec(ctx, `
		INSERT INTO core.mandate (person_id, mandate_type, institution, constituency, role, portefeuille, validity)
		SELECT person_id, mandate_type::core.mandate_type, institution::core.institution,
		       constituency, role, portefeuille, daterange(debut::date, fin::date, '[]')
		  FROM tmp_mandat
		 ORDER BY rn
		ON CONFLICT DO NOTHING`)
	if err != nil {
		return 0, err
	}
	return int(res.RowsAffected()), nil
}

// copyAffiliations : même patron que copyMandates pour core.affiliation —
// la contrainte d'exclusion n'y interdit qu'appartenir à deux groupes
// parlementaires en même temps (siéger dans plusieurs commissions à la fois
// est normal), donc ORDER BY rn a la même portée limitée qu'avant.
func copyAffiliations(ctx context.Context, tx pgx.Tx, batch []affiliationRow) (int, error) {
	if len(batch) == 0 {
		return 0, nil
	}
	if _, err := tx.Exec(ctx, `
		CREATE TEMP TABLE tmp_affiliation (
			rn int, person_id bigint, organization_id bigint, organization_kind text,
			role text, via text, debut text, fin text
		) ON COMMIT DROP`); err != nil {
		return 0, err
	}
	rows := make([][]any, len(batch))
	for i, l := range batch {
		rows[i] = []any{l.rn, l.personID, l.organizationID, l.organizationKind,
			nullable(l.role), l.via, l.debut, nullable(l.fin)}
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"tmp_affiliation"},
		[]string{"rn", "person_id", "organization_id", "organization_kind", "role", "via", "debut", "fin"},
		pgx.CopyFromRows(rows)); err != nil {
		return 0, err
	}
	res, err := tx.Exec(ctx, `
		INSERT INTO core.affiliation (person_id, organization_id, organization_kind, role, validity, declared_via)
		SELECT person_id, organization_id, organization_kind::core.organization_kind, role,
		       daterange(debut::date, fin::date, '[]'), via::core.affiliation_source
		  FROM tmp_affiliation
		 ORDER BY rn
		ON CONFLICT DO NOTHING`)
	if err != nil {
		return 0, err
	}
	return int(res.RowsAffected()), nil
}

// patchOverlaps règle le chevauchement de deux jours que la source publie à
// chaque changement de législature.
//
// La quatorzième législature s'achève le 20 juin 2017 et la quinzième débute
// le 18 : les deux dates sont justes — l'Assemblée sortante siège jusqu'à ce
// que la nouvelle soit constituée — mais la contrainte d'exclusion, elle, voit
// deux mandats simultanés et refuse le second. Le prix était lourd : 1 258
// mandats de député dans la source, 64 en base, et pas un message. Chaque
// député n'y gardait que sa première élection.
//
// Le recollement clôt un mandat la veille du suivant. C'est ce que la source
// veut dire, et c'est la seule lecture compatible avec un siège qui ne se
// détient pas deux fois. Elle ne vaut QUE pour les sièges parlementaires : un
// ministre peut cumuler deux portefeuilles, et ses chevauchements restent des
// faits, pas des bavures.
func patchOverlaps(mandates []mandate, personByUID map[string]int64) map[string]string {
	type key struct {
		pid   int64
		type_ string
	}
	chains := map[key][]*mandate{}
	for i := range mandates {
		m := &mandates[i]
		t := m.BodyType.String()
		if t != "ASSEMBLEE" && t != "SENAT" {
			continue
		}
		pid, ok := personByUID[m.ActorRef.String()]
		if !ok || m.DateDebut.String() == "" {
			continue
		}
		chains[key{pid, t}] = append(chains[key{pid, t}], m)
	}

	ends := map[string]string{}
	for _, chain := range chains {
		// mandates est déjà trié par date de début ; chain en hérite.
		for i := 0; i < len(chain)-1; i++ {
			fin, nextStart := chain[i].DateFin.String(), chain[i+1].DateDebut.String()
			if fin == "" || fin < nextStart {
				continue
			}
			d, err := time.Parse("2006-01-02", nextStart)
			if err != nil {
				continue
			}
			dayBefore := d.AddDate(0, 0, -1).Format("2006-01-02")
			// Un mandat qui commencerait après sa propre fin corrigée est une
			// vraie anomalie de source : elle reste signalée par l'absence.
			if dayBefore < chain[i].DateDebut.String() {
				continue
			}
			ends[chain[i].UID.String()] = dayBefore
		}
	}
	return ends
}

// Normalize reconstruit core à partir de raw. L'opération est idempotente :
// c'est l'invariant central du projet (db/README.md).
func Normalize(ctx context.Context, pool *pgxpool.Pool) error {
	// core est une fonction pure de raw : on reconstruit, on ne complète pas.
	// Sans cela, rejouer l'ingestion dupliquerait mandats et appartenances, et
	// l'invariant de reconstructibilité serait faux.
	// core est une fonction pure de raw : on reconstruit, on ne complète pas.
	// Mais un connecteur ne reconstruit QUE CE QU'IL POSSÈDE. Un TRUNCATE
	// global sur core.organization emportait en cascade les comptes CNCCFP et
	// les classifications tierces, qui viennent d'autres sources — régression
	// réelle, détectée en production locale et gardée depuis par cmd/verify.
	// Remise à zéro complète de ce que ce connecteur possède, EN UNE FOIS et
	// dans l'ordre des dépendances. Pas de TRUNCATE CASCADE : sa portée a déjà
	// dépassé deux fois ce périmètre, détruisant les comptes CNCCFP puis les
	// scrutins et leurs 1,27 million de votes.
	// EN UNE TRANSACTION. Ces suppressions s'enchaînent dans l'ordre des
	// dépendances ; si l'une échoue à mi-parcours et que les précédentes ont
	// déjà été validées, la base reste à moitié vidée — 1,27 million de votes
	// effacés, les organisations encore là, et plus aucun moyen de savoir où on
	// en était. C'est arrivé : deux exécutions concurrentes se sont marché
	// dessus, l'une reconstruisant ce que l'autre effaçait, et le message final
	// parlait d'une clé étrangère au lieu de parler d'une course.
	//
	// La décision de sauter la reconstruction des votes (core.scrutin/
	// core.ballot, voir normalizeScrutins) doit être prise ICI, avant cette
	// même transaction — pas à l'intérieur de normalizeScrutins, qui ne
	// serait atteinte qu'après que ballot/ballot_group aient déjà été vidés
	// ci-dessous. Un repère consulté trop tard verrait une table vide et la
	// prendrait, à tort, pour une reconstruction déjà sautée.
	scrutinsCount, scrutinsHigh, err := rawWatermark(ctx, pool, "an.scrutin")
	if err != nil {
		return fmt.Errorf("empreinte des scrutins : %w", err)
	}
	scrutinsUnchanged, scrutinsReason, err := watermarkDiff(ctx, pool, watermarkScrutins, scrutinsCount, scrutinsHigh)
	if err != nil {
		return fmt.Errorf("empreinte des scrutins : %w", err)
	}

	// core.organization est TOUJOURS détruite puis reconstruite (identity
	// column : un id d'organisation change à chaque cycle, même quand rien
	// n'a changé) — sauf ici : si rien n'est arrivé pour an.organe depuis la
	// dernière fois, la détruire casserait la clé étrangère de core.ballot
	// vers l'organisation sous laquelle un vote a été enregistré, alors que
	// core.ballot vient justement d'être laissée intacte ci-dessus. Les deux
	// repères doivent donc être vrais ensemble pour que sauter le premier
	// soit sûr.
	bodyCount, bodyHigh, err := rawWatermark(ctx, pool, "an.organe")
	if err != nil {
		return fmt.Errorf("empreinte des organes : %w", err)
	}
	bodyUnchanged, bodyReason, err := watermarkDiff(ctx, pool, watermarkBodies, bodyCount, bodyHigh)
	if err != nil {
		return fmt.Errorf("empreinte des organes : %w", err)
	}
	// Les deux repères doivent être vrais ensemble : core.ballot référence à
	// la fois un scrutin (id stable, upserté par source_uid) et parfois une
	// organisation (id instable, détruite puis recréée). Sauter sa
	// reconstruction n'est sûr que si NI L'UN NI L'AUTRE n'a de raison de
	// bouger.
	skipBallots := scrutinsUnchanged && bodyUnchanged
	// Ce qui suit prend un moment (le rebuild de core.ballot, plus d'une
	// minute sur ~1,3 M lignes) : dire POURQUOI il a lieu, avant qu'il ne
	// commence, plutôt que de laisser deviner si c'était évitable.
	ballotsReason := scrutinsReason
	if !bodyUnchanged {
		if ballotsReason != "" {
			ballotsReason += "; " + bodyReason
		} else {
			ballotsReason = bodyReason
		}
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	resets := []string{}
	if !skipBallots {
		// Portée limitée à l'Assemblée : un DELETE global emporterait les votes
		// du Parlement européen, qui viennent d'un autre connecteur. Omises
		// entièrement quand les scrutins et les organisations sont tous deux
		// inchangés : normalizeScrutins va alors sauter sa propre
		// reconstruction, et ces trois tables doivent donc rester telles que
		// la dernière reconstruction les a laissées.
		resets = append(resets,
			`DELETE FROM core.ballot_group_exception e USING core.scrutin s
			  WHERE s.id = e.scrutin_id AND s.institution = 'ASSEMBLEE_NATIONALE'`,
			`DELETE FROM core.ballot_group g USING core.scrutin s
			  WHERE s.id = g.scrutin_id AND s.institution = 'ASSEMBLEE_NATIONALE'`,
			`DELETE FROM core.ballot b USING core.scrutin s
			  WHERE s.id = b.scrutin_id AND s.institution = 'ASSEMBLEE_NATIONALE'`)
	}

	resets = append(resets, []string{
		// Les affiliations proviennent toutes de l'Assemblée aujourd'hui ; la
		// portée est bornée malgré tout, pour que l'arrivée d'un connecteur
		// d'affiliations sénatoriales ne fasse pas de dégât silencieux.
		`DELETE FROM core.affiliation a
		  WHERE EXISTS (SELECT 1 FROM core.organization_identifier i
		                WHERE i.organization_id = a.organization_id AND i.scheme = 'AN_ORGANE')`,
		// Les nuances sont attribuées à des mandats locaux par le connecteur
		// des communes. L'Assemblée n'en produit aucune, et n'a donc rien à
		// effacer ici : la ligne est retirée plutôt que bornée.
		// Portée limitée aux mandats que CE connecteur crée. « institution IS
		// NULL » couvrait autrefois les seuls mandats ministériels ; depuis que
		// le RNE est chargé, il couvrirait aussi 613 000 mandats locaux et les
		// présidences de la République, qu'une simple renormalisation de
		// l'Assemblée effacerait sans un mot.
		`DELETE FROM core.mandate
		  WHERE institution = 'ASSEMBLEE_NATIONALE'
		     OR (institution IS NULL AND mandate_type = 'MINISTRE')`,
		// Le fichier de l'Assemblée publie aussi des mandats de sénateur. Pour
		// qui n'a pas de matricule du Sénat, ce connecteur en est la seule
		// source : il les reconstruit, sans quoi une fin de mandat publiée
		// ensuite serait rejetée par l'ancienne ligne.
		`DELETE FROM core.mandate m
		  WHERE m.mandate_type = 'SENATEUR' AND m.institution = 'SENAT'
		    AND EXISTS (SELECT 1 FROM core.person_identifier i
		                 WHERE i.person_id = m.person_id AND i.scheme = 'AN_ACTEUR')
		    AND NOT EXISTS (SELECT 1 FROM core.person_identifier i
		                     WHERE i.person_id = m.person_id AND i.scheme = 'SENAT_MATRICULE')`,
		// Les dossiers doivent partir avant les organisations : texte_author et
		// dossier_author y renvoient.
		// TOUTES ces suppressions sont bornées à l'Assemblée. Elles ne
		// l'étaient pas, et le prix a été payé : un `DELETE FROM core.dossier`
		// sans clause a emporté les 8 412 dossiers du Sénat et les 17 660
		// assignations de thèmes qui s'y rattachaient, faisant tomber
		// l'héritage de thèmes par la navette (D-019) de 4 806 à 0.
		// Le filtre sur les colonnes à vider n'est pas là pour la
		// sélectivité de « institution » (toutes les interventions viennent
		// aujourd'hui de l'Assemblée) : sans lui, chaque renormalisation
		// réécrivait les 260 000 lignes de core.intervention même quand
		// dossier_id y était déjà NULL partout — plus d'une minute d'E/S pour
		// ne rien changer. Idem pour core.scrutin, dans une moindre mesure.
		`UPDATE core.scrutin SET dossier_id = NULL, texte_id = NULL, amendement_id = NULL
		  WHERE institution = 'ASSEMBLEE_NATIONALE'
		    AND (dossier_id IS NOT NULL OR texte_id IS NOT NULL OR amendement_id IS NOT NULL)`,
		// Les interventions en séance pointent le dossier discuté. Elles
		// survivent à la renormalisation — elles viennent d'un autre jeu — mais
		// leur pointeur, lui, désigne des dossiers sur le point de disparaître.
		`UPDATE core.intervention SET dossier_id = NULL
		  WHERE institution = 'ASSEMBLEE_NATIONALE' AND dossier_id IS NOT NULL`,
		// core.amendement, core.texte et core.dossier ne sont PLUS wipés ici
		// (voir NormalizeDossiers/normalizeDocuments, internal/an/dossiers.go :
		// un MERGE sur une vue scopée à l'Assemblée les remplace) — l'ancien
		// commentaire disait juste : « rebâtir core.texte sans les effacer
		// d'abord faisait échouer la normalisation, la contrainte a tenu » —
		// cette contrainte tenait PARCE QUE core.texte recevait un id neuf à
		// chaque passage ; un MERGE garde l'id stable, donc plus rien ne
		// pend au-dessus du vide qu'un DELETE laissait derrière lui. C'est
		// aussi ce qui rend le NOT EXISTS d'internal/an/exposes.go enfin
		// utile : sans id stable, il ne pouvait jamais reconnaître un texte
		// déjà pourvu d'un exposé (mesuré : ~47 minutes perdues à tout
		// retélécharger, une requête toutes les 400 ms, à chaque
		// renormalisation).
		`DELETE FROM core.lecture l USING core.dossier d
		  WHERE d.id = l.dossier_id AND d.institution = 'ASSEMBLEE_NATIONALE'`,
		`DELETE FROM core.dossier_author a USING core.dossier d
		  WHERE d.id = a.dossier_id AND d.institution = 'ASSEMBLEE_NATIONALE'`,
		`DELETE FROM core.texte_author a USING core.texte t
		  WHERE t.id = a.texte_id AND t.institution = 'ASSEMBLEE_NATIONALE'`,
	}...)

	// core.organization n'est plus wipée ici : normalizeBodies en fait
	// désormais un MERGE (voir plus haut) — un id d'organisation stable est
	// ce que core.amendement_attribution.organization_id exige maintenant
	// que core.amendement lui-même ne disparaît plus à chaque passage (même
	// gotcha que core.texte, voir le commentaire au-dessus de normalize's
	// texte/dossier resets). core.party_group_link n'a jamais eu besoin
	// d'être touché ici : internal/carto/carto.go fait déjà sa propre
	// remise à zéro scopée (mapping_revision_id) dans l'étape « carto »,
	// qui s'exécute après « normalize » dans le graphe de dépendance.
	// Les PERSONNES ne sont plus détruites. Elles l'étaient quand l'Assemblée
	// en était le seul producteur ; depuis que le RNE et la HATVP y
	// rattachent des mandats et des déclarations, effacer une personne parce
	// qu'elle est députée emporterait son mandat de maire. Elles sont donc
	// mises à jour en place, par leur identifiant.

	for _, q := range resets {
		if _, err := tx.Exec(ctx, q); err != nil {
			return fmt.Errorf("remise à zéro : %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("remise à zéro : %w", err)
	}

	// Un NOTICE avant chaque phase, pas seulement le compte après : sans ça,
	// « etape=normalize » puis plus rien pendant plusieurs minutes se lit
	// comme une commande bloquée plutôt que comme une phase en cours — voir
	// la session qui a introduit ce commentaire (normalize seule, sur une
	// base réelle, prend facilement deux minutes).
	logs.Notice("normalizing organizations")
	orgByUID, err := normalizeBodies(ctx, pool)
	if err != nil {
		return fmt.Errorf("organes : %w", err)
	}
	// normalizeBodies upserte par slug (id stable) plutôt que d'écraser :
	// enregistrer ce repère seulement APRÈS son succès, jamais avant, sinon
	// une organisation en cours d'écriture au moment d'un plantage serait
	// prise pour déjà à jour au prochain essai.
	if err := recordWatermark(ctx, pool, watermarkBodies, bodyCount, bodyHigh); err != nil {
		return fmt.Errorf("organes : %w", err)
	}
	logs.Notice(logs.Plural(len(orgByUID), "organization") + " normalized")

	logs.Notice("normalizing MPs")
	personByUID, err := normalizeActors(ctx, pool)
	if err != nil {
		return fmt.Errorf("acteurs : %w", err)
	}
	logs.Notice(logs.Plural(len(personByUID), "MP") + " normalized")

	labels, err := bodyLabels(ctx, pool)
	if err != nil {
		return fmt.Errorf("libellés d'organes : %w", err)
	}

	logs.Notice("normalizing mandates and affiliations")
	nMandates, err := normalizeMandates(ctx, pool, personByUID, orgByUID, labels)
	if err != nil {
		return fmt.Errorf("mandats : %w", err)
	}
	logs.Notice(fmt.Sprintf("%d mandates and affiliations normalized", nMandates))

	logs.Notice("normalizing votes")
	nScr, nBal, err := normalizeScrutins(ctx, pool, personByUID, orgByUID,
		skipBallots, ballotsReason, scrutinsCount, scrutinsHigh)
	if err != nil {
		return fmt.Errorf("scrutins : %w", err)
	}
	logs.Notice(fmt.Sprintf("%s normalized, %s", logs.Plural(nScr, "roll-call vote"), logs.Plural(nBal, "individual ballot")))

	logs.Notice("normalizing bills")
	if err := NormalizeDossiers(ctx, pool, personByUID, orgByUID); err != nil {
		return fmt.Errorf("dossiers : %w", err)
	}
	return nil
}

// hatvpRef isole la référence HATVP portée par l'URI que publie le fichier
// acteurs, ou "" si l'acteur n'en a pas.
func hatvpRef(uri string) string {
	if uri == "" {
		return ""
	}
	return uri[strings.LastIndex(uri, "/")+1:]
}
