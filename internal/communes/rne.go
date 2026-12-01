package communes

import (
	"context"
	"fmt"
	"strings"

	"github.com/faits-politiques/faits-politiques/internal/archive"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Le RNE dit QUI détient quel mandat, et rien de plus : aucune nuance politique
// (D-022). C'est pourtant la seule source qui couvre tous les niveaux d'un coup
// — du conseiller municipal au député européen — et donc la seule qui permette
// de dresser la liste des mandats actuels d'une personne sans la recomposer
// source par source.
var SourceRNE = archive.Source{
	Slug: "rne", Label: "Répertoire national des élus",
	Publisher: "Ministère de l'Intérieur / DILA", Tier: "PRIMARY_OFFICIAL",
	License:     "Licence Ouverte v2.0",
	ReuseClass:  "OPEN",
	Attribution: "Source : Répertoire national des élus, ministère de l'Intérieur",
	Cadence:     "trimestrielle",
	Notes: "Ne contient AUCUNE nuance politique. Ne porte que les mandats en " +
		"cours : un mandat qui en disparaît est conservé et marqué, sans date de fin.",
}

const rneBase = "https://static.data.gouv.fr/resources/repertoire-national-des-elus-1/"

// Les sept fichiers du répertoire, avec le type de mandat correspondant et la
// colonne qui situe le mandat dans l'espace. Les URL portent l'horodatage de
// la publication : c'est cette version-là qui est scellée, pas « la dernière ».
//
// labelColumn nomme la colonne du libellé quand elle ne se déduit pas de
// celle du code en remplaçant « Code » par « Libellé ». C'est le cas du fichier
// des conseillers communautaires, dont l'identifiant est « N° SIREN » et le
// libellé « Libellé de l'EPCI ». La version précédente y cherchait une colonne
// « Code de la commune » qui n'existe pas dans ce fichier : les 62 123 mandats
// communautaires arrivaient en base SANS aucune localisation, et aucune page ne
// pouvait dire de quelle intercommunalité un élu était conseiller.
var rneFiles = []struct {
	url, mandateType, communeColumn, constituencyColumn, labelColumn string
}{
	{rneBase + "20261120-104746/elus-maire-mai.csv", "MAIRE", "Code de la commune", "", ""},
	{rneBase + "20261120-105204/elus-conseiller-municipal-cm.csv", "CONSEILLER_MUNICIPAL", "Code de la commune", "", ""},
	{rneBase + "20261120-104541/elus-conseiller-communautaire-epci.csv", "CONSEILLER_COMMUNAUTAIRE", "", "N° SIREN", "Libellé de l'EPCI"},
	{rneBase + "20261120-104558/elus-conseiller-departemental-cd.csv", "CONSEILLER_DEPARTEMENTAL", "", "Code du canton", ""},
	{rneBase + "20261120-104618/elus-conseiller-regional-cr.csv", "CONSEILLER_REGIONAL", "", "Code de la région", ""},
	{rneBase + "20261120-104706/elus-senateur-sen.csv", "SENATEUR", "", "Code du département", ""},
	{rneBase + "20261120-104722/elus-depute-dep.csv", "DEPUTE", "", "Code de la circonscription législative", ""},
	{rneBase + "20261120-104651/elus-representant-parlement-europeen-rpe.csv", "DEPUTE_EUROPEEN", "", "", ""},
}

func IngestRNE(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive) error {
	srcID, err := arch.EnsureSource(ctx, SourceRNE)
	if err != nil {
		return err
	}
	runID, err := arch.StartRun(ctx, srcID, ConnectorVersion)
	if err != nil {
		return err
	}
	fail := func(err error) error {
		arch.EndRun(ctx, runID, "FAILED", nil, err.Error())
		return err
	}

	// Le fichier des conseillers municipaux compte à lui seul un demi-million
	// de lignes. Une boucle qui interrogerait la base par ligne ferait plus
	// d'un million d'allers-retours ; tout se fait donc en deux temps : un COPY
	// des lignes brutes dans une table temporaire, puis des requêtes
	// ensemblistes qui ne touchent la base qu'une fois chacune.
	var lignes, publications [][]any
	for _, f := range rneFiles {
		publie, err := rnePublicationDate(f.url)
		if err != nil {
			return fail(err)
		}
		publications = append(publications, []any{f.mandateType, publie})
		fetched, err := arch.Fetch(ctx, srcID, runID, f.url, ".csv")
		if err != nil {
			return fail(err)
		}
		recs, err := readCSV(fetched.Path, ';')
		if err != nil {
			return fail(err)
		}
		for _, r := range recs {
			nom, prenom := r["Nom de l'élu"], r["Prénom de l'élu"]
			debut := firstNonEmpty(r["Date de début de la fonction"], r["Date de début du mandat"])
			if nom == "" || prenom == "" || debut == "" {
				continue
			}
			var commune, circo any
			if f.communeColumn != "" {
				if c := r[f.communeColumn]; c != "" {
					commune = c
				}
			}
			if f.constituencyColumn != "" {
				labelCol := f.labelColumn
				if labelCol == "" {
					labelCol = strings.Replace(f.constituencyColumn, "Code", "Libellé", 1)
				}
				libelle := r[labelCol]
				if v := strings.TrimSpace(r[f.constituencyColumn] + " " + libelle); v != "" {
					circo = v
				}
			}
			lignes = append(lignes, []any{
				f.mandateType, commune, circo, nom, prenom,
				nullIfEmpty(r["Date de naissance"]), debut, nullIfEmpty(r["Libellé de la fonction"]),
				nullIfEmpty(r["Code de la catégorie socio-professionnelle"]),
				nullIfEmpty(r["Libellé de la catégorie socio-professionnelle"]),
				// Le début du mandat, distinct de celui de la fonction : c'est
				// lui qui dit si l'élu a entamé un autre mandat.
				firstNonEmpty(r["Date de début du mandat"], debut),
			})
		}
		fmt.Printf("    %-26s %6d lignes\n", f.mandateType, len(recs))
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		CREATE TEMP TABLE rne_in (
		  mandate_type text, commune_code text, constituency text,
		  nom text, prenom text, naissance date, debut date, fonction text,
		  csp_code text, csp_libelle text, debut_mandat date
		) ON COMMIT DROP`); err != nil {
		return fail(err)
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"rne_in"},
		[]string{"mandate_type", "commune_code", "constituency", "nom", "prenom",
			"naissance", "debut", "fonction", "csp_code", "csp_libelle", "debut_mandat"},
		pgx.CopyFromRows(lignes)); err != nil {
		return fail(fmt.Errorf("copie des élus : %w", err))
	}

	// La clé naturelle : le RNE ne publie aucun identifiant d'élu. Elle est
	// lisible et reproductible, et dit exactement sur quoi repose l'identité.
	if _, err := tx.Exec(ctx, `
		ALTER TABLE rne_in ADD COLUMN cle text;
		UPDATE rne_in SET cle = 'RNE:' || core.f_unaccent(lower(nom || '-' || prenom))
		                      || ':' || coalesce(naissance::text, '');
		CREATE INDEX ON rne_in (cle);
		ANALYZE rne_in`); err != nil {
		return fail(err)
	}

	// Les élus de communes absentes du COG sont écartés, pas rattachés de force.
	if _, err := tx.Exec(ctx, fmt.Sprintf(`
		CREATE TEMP TABLE rne_hors_cog ON COMMIT DROP AS
		  SELECT DISTINCT r.cle, r.mandate_type FROM rne_in r
		   WHERE r.commune_code IS NOT NULL
		     AND NOT EXISTS (SELECT 1 FROM ref.commune c
		                     WHERE c.code_insee = r.commune_code
		                       AND c.cog_millesime = %d)`, COGVintage)); err != nil {
		return fail(err)
	}
	var outsideCOG int64
	if err := tx.QueryRow(ctx, `
		WITH d AS (
		  DELETE FROM rne_in r
		   WHERE r.commune_code IS NOT NULL
		     AND NOT EXISTS (SELECT 1 FROM ref.commune c
		                     WHERE c.code_insee = r.commune_code
		                       AND c.cog_millesime = $1)
		  RETURNING 1)
		SELECT count(*) FROM d`, COGVintage).Scan(&outsideCOG); err != nil {
		return fail(err)
	}

	// Réconciliation sur le triplet EXACT (nom, prénom, date de naissance),
	// insensible aux accents et à la casse. C'est assez discriminant pour valoir
	// identifiant, et assez strict pour qu'aucune approximation ne s'y glisse.
	// Sans date de naissance, aucun rapprochement n'est tenté : deux homonymes
	// resteront deux personnes, ce qui est le sens de l'erreur le moins grave.
	//
	// C'est ce rapprochement qui rend la frise possible : un candidat qui fut
	// conseiller municipal, puis député, puis ministre, est UNE personne.
	if _, err := tx.Exec(ctx, `
		CREATE TEMP TABLE rne_pers ON COMMIT DROP AS
		  SELECT DISTINCT ON (cle) cle, nom, prenom, naissance FROM rne_in ORDER BY cle;
		ALTER TABLE rne_pers ADD COLUMN person_id bigint;
		CREATE UNIQUE INDEX ON rne_pers (cle)`); err != nil {
		return fail(err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE rne_pers r SET person_id = p.id
		  FROM core.person p
		 WHERE r.naissance IS NOT NULL
		   AND p.birth_date = r.naissance
		   AND core.f_unaccent(lower(p.family_name)) = core.f_unaccent(lower(r.nom))
		   AND core.f_unaccent(lower(p.given_name))  = core.f_unaccent(lower(r.prenom))`); err != nil {
		return fail(err)
	}
	var reconciled int64
	if err := tx.QueryRow(ctx,
		`SELECT count(*) FROM rne_pers WHERE person_id IS NOT NULL`).Scan(&reconciled); err != nil {
		return fail(err)
	}

	if _, err := tx.Exec(ctx, `
		WITH neuves AS (
		  INSERT INTO core.person (slug, family_name, given_name, birth_date)
		  SELECT core.f_unaccent(lower(regexp_replace(prenom || '-' || nom, '[^a-zA-Z0-9]+', '-', 'g')))
		         || '-' || substr(md5(cle), 1, 8),
		         nom, prenom, naissance
		    FROM rne_pers WHERE person_id IS NULL
		  RETURNING id, family_name, given_name, birth_date)
		UPDATE rne_pers r SET person_id = n.id
		  FROM neuves n
		 WHERE r.person_id IS NULL AND r.nom = n.family_name
		   AND r.prenom = n.given_name AND r.naissance IS NOT DISTINCT FROM n.birth_date`); err != nil {
		return fail(fmt.Errorf("création des personnes : %w", err))
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO core.person_identifier (person_id, scheme, value)
		SELECT person_id, 'RNE', cle FROM rne_pers WHERE person_id IS NOT NULL
		ON CONFLICT (scheme, value) DO NOTHING`); err != nil {
		return fail(err)
	}

	// La catégorie socio-professionnelle, quand la source la publie. coalesce :
	// une valeur déjà présente n'est pas écrasée par une absence.
	if _, err := tx.Exec(ctx, `
		UPDATE core.person p
		   SET csp_code = coalesce(p.csp_code, x.csp_code),
		       csp_libelle = coalesce(p.csp_libelle, x.csp_libelle)
		  FROM (SELECT DISTINCT ON (cle) cle, csp_code, csp_libelle FROM rne_in
		         WHERE csp_libelle IS NOT NULL ORDER BY cle) x
		  JOIN rne_pers r USING (cle)
		 WHERE p.id = r.person_id`); err != nil {
		return fail(err)
	}

	// Un mandat publié par personne et par type, le plus ancien s'il y en a
	// plusieurs. La réconciliation (rne_mandats.go) conserve ce qui a disparu.
	if _, err := tx.Exec(ctx, `
		CREATE TEMP TABLE rne_src ON COMMIT DROP AS
		  SELECT DISTINCT ON (p.person_id, r.mandate_type)
		         p.person_id, r.mandate_type::core.mandate_type AS mandate_type,
		         r.commune_code, r.constituency, r.debut, r.debut_mandat, r.fonction AS role
		    FROM rne_in r JOIN rne_pers p USING (cle)
		   ORDER BY p.person_id, r.mandate_type, r.debut;
		CREATE INDEX ON rne_src (person_id, mandate_type);
		CREATE TEMP TABLE rne_ecartes ON COMMIT DROP AS
		  SELECT DISTINCT i.person_id, h.mandate_type::core.mandate_type AS mandate_type
		    FROM rne_hors_cog h
		    JOIN core.person_identifier i ON i.scheme = 'RNE' AND i.value = h.cle;
		CREATE TEMP TABLE rne_publication (mandate_type core.mandate_type, publie date)
		  ON COMMIT DROP;
		ANALYZE rne_src`); err != nil {
		return fail(err)
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"rne_publication"},
		[]string{"mandate_type", "publie"}, pgx.CopyFromRows(publications)); err != nil {
		return fail(fmt.Errorf("dates de publication : %w", err))
	}
	bilan, err := reconcileRNEMandates(ctx, tx)
	if err != nil {
		return fail(fmt.Errorf("réconciliation des mandats : %w", err))
	}

	if err := tx.Commit(ctx); err != nil {
		return fail(err)
	}
	arch.EndRun(ctx, runID, "SUCCESS", map[string]any{
		"mandats": bilan.Ajoutes + bilan.MisAJour, "ajoutes": bilan.Ajoutes,
		"mis_a_jour": bilan.MisAJour, "repris": bilan.Repris,
		"clos_nouveau_mandat": bilan.ClosNouveauMandat, "clos_absents": bilan.ClosAbsents,
		"reconciliees": reconciled, "hors_cog": outsideCOG}, "")
	fmt.Printf("  RNE : %d mandats ajoutés, %d mis à jour, %d rouverts, %d clos (nouveau mandat), "+
		"%d clos (absents du répertoire) ; %d personnes déjà connues reconnues, %d élus hors COG écartés\n",
		bilan.Ajoutes, bilan.MisAJour, bilan.Repris, bilan.ClosNouveauMandat, bilan.ClosAbsents,
		reconciled, outsideCOG)
	return nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
