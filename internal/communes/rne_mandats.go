package communes

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
)

// CauseAbsentRNE marque dans core.mandate.cause_fin un mandat conservé alors
// que le répertoire ne le mentionne plus. La borne haute de sa validité n'est
// pas une date de fin : le répertoire n'en publie aucune.
const CauseAbsentRNE = "ABSENT_DU_RNE"

// En dessous de cette part des mandats ouverts, un fichier du répertoire est
// tenu pour incomplet et le chargement s'arrête, plutôt que de clore des
// milliers de mandats sur la foi d'un fichier tronqué. Le seuil ne joue qu'à
// partir de partMinimaleOuverts mandats ouverts.
const (
	partMinimalePubliee = 0.8
	partMinimaleOuverts = 100
)

var rePublication = regexp.MustCompile(`/(\d{8})-\d{6}/`)

// rnePublicationDate lit la date de publication dans l'adresse d'un fichier du
// répertoire, qui porte l'horodatage du dépôt.
func rnePublicationDate(url string) (time.Time, error) {
	m := rePublication.FindStringSubmatch(url)
	if m == nil {
		return time.Time{}, fmt.Errorf("%s : adresse sans horodatage de publication", url)
	}
	return time.Parse("20060102", m[1])
}

type rneBilan struct {
	Repris, ClosNouveauMandat, ClosAbsents, MisAJour, Ajoutes int64
}

// reconcileRNEMandates confronte les mandats que le répertoire a créés à ce
// qu'il publie aujourd'hui. Elle lit trois tables temporaires préparées par
// l'appelant :
//
//	rne_src(person_id, mandate_type, commune_code, constituency, debut,
//	        debut_mandat, role)   un mandat publié par personne et par type
//	rne_ecartes(person_id, mandate_type)  publiés mais non chargés (hors COG)
//	rne_publication(mandate_type, publie) date de publication de chaque fichier
//
// Le répertoire possède les cinq types locaux, et les mandats nationaux sans
// institution qu'il ajoute là où l'Assemblée, le Sénat et le Parlement européen
// ne disent rien. Rien n'est effacé parce qu'il a disparu du répertoire : un
// mandat absent est borné et marqué.
func reconcileRNEMandates(ctx context.Context, tx pgx.Tx) (rneBilan, error) {
	var b rneBilan
	if _, err := tx.Exec(ctx, `
		CREATE OR REPLACE TEMPORARY VIEW rne_mandats AS
		SELECT * FROM core.mandate m
		 WHERE m.mandate_type IN ('MAIRE','CONSEILLER_MUNICIPAL','CONSEILLER_COMMUNAUTAIRE',
		                          'CONSEILLER_DEPARTEMENTAL','CONSEILLER_REGIONAL')
		    OR (m.institution IS NULL
		        AND m.mandate_type IN ('DEPUTE','SENATEUR','DEPUTE_EUROPEEN')
		        AND EXISTS (SELECT 1 FROM core.person_identifier i
		                     WHERE i.person_id = m.person_id AND i.scheme = 'RNE'))`); err != nil {
		return b, err
	}

	rows, err := tx.Query(ctx, `
		SELECT p.mandate_type::text,
		       (SELECT count(*) FROM rne_src s WHERE s.mandate_type = p.mandate_type),
		       (SELECT count(*) FROM rne_mandats m
		         WHERE m.mandate_type = p.mandate_type AND upper_inf(m.validity)
		           AND lower(m.validity) < p.publie)
		  FROM rne_publication p`)
	if err != nil {
		return b, err
	}
	for rows.Next() {
		var typ string
		var published, open int64
		if err := rows.Scan(&typ, &published, &open); err != nil {
			rows.Close()
			return b, err
		}
		if open >= partMinimaleOuverts && float64(published) < partMinimalePubliee*float64(open) {
			rows.Close()
			return b, fmt.Errorf("%s : %d mandats publiés pour %d ouverts en base — fichier incomplet ?",
				typ, published, open)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return b, err
	}

	steps := []struct {
		name  string
		count *int64
		sql   string
		cause bool
	}{
		// Un mandat clos que le répertoire mentionne de nouveau, sans nouveau
		// début de mandat, est rouvert : la publication précédente l'avait omis.
		{"reprise", &b.Repris, `
			WITH repris AS (
			  SELECT DISTINCT ON (m.person_id, m.mandate_type) m.id
			    FROM rne_mandats m
			    JOIN rne_src s ON s.person_id = m.person_id AND s.mandate_type = m.mandate_type
			   WHERE m.cause_fin = $1 AND s.debut_mandat <= lower(m.validity)
			     AND NOT EXISTS (SELECT 1 FROM core.mandate o
			           WHERE o.person_id = m.person_id AND o.mandate_type = m.mandate_type
			             AND o.id <> m.id
			             AND o.validity && daterange(lower(m.validity), NULL, '[)'))
			   ORDER BY m.person_id, m.mandate_type, lower(m.validity) DESC)
			UPDATE core.mandate m
			   SET validity = daterange(lower(m.validity), NULL, '[)'), cause_fin = NULL
			  FROM repris r WHERE m.id = r.id`, true},
		// Un début de mandat postérieur au mandat ouvert : c'en est un autre.
		{"nouveau mandat", &b.ClosNouveauMandat, `
			UPDATE core.mandate m
			   SET validity = daterange(lower(m.validity),
			         greatest(least(p.publie, s.debut), lower(m.validity) + 1), '[)'),
			       cause_fin = $1
			  FROM rne_mandats o
			  JOIN rne_src s ON s.person_id = o.person_id AND s.mandate_type = o.mandate_type
			  JOIN rne_publication p ON p.mandate_type = o.mandate_type
			 WHERE m.id = o.id AND upper_inf(m.validity) AND s.debut_mandat > lower(m.validity)`, true},
		{"absents", &b.ClosAbsents, `
			UPDATE core.mandate m
			   SET validity = daterange(lower(m.validity), p.publie, '[)'), cause_fin = $1
			  FROM rne_mandats o
			  JOIN rne_publication p ON p.mandate_type = o.mandate_type
			 WHERE m.id = o.id AND upper_inf(m.validity) AND lower(m.validity) < p.publie
			   AND NOT EXISTS (SELECT 1 FROM rne_src s
			         WHERE s.person_id = o.person_id AND s.mandate_type = o.mandate_type)
			   AND NOT EXISTS (SELECT 1 FROM rne_ecartes e
			         WHERE e.person_id = o.person_id AND e.mandate_type = o.mandate_type)`, true},
		// Les mandats clos laissent la place au mandat publié qui les recouvre.
		{"recouverts", nil, `
			DELETE FROM core.mandate m
			 USING rne_src s
			 WHERE s.person_id = m.person_id AND s.mandate_type = m.mandate_type
			   AND m.cause_fin = $1 AND lower(m.validity) >= s.debut`, true},
		{"bornés", nil, `
			UPDATE core.mandate m
			   SET validity = daterange(lower(m.validity), s.debut, '[)')
			  FROM rne_src s
			 WHERE s.person_id = m.person_id AND s.mandate_type = m.mandate_type
			   AND m.cause_fin = $1
			   AND lower(m.validity) < s.debut AND upper(m.validity) > s.debut`, true},
		{"mises à jour", &b.MisAJour, `
			UPDATE core.mandate m
			   SET commune_code = s.commune_code, constituency = s.constituency,
			       validity = daterange(s.debut, NULL, '[)'), role = s.role
			  FROM rne_mandats o
			  JOIN rne_src s ON s.person_id = o.person_id AND s.mandate_type = o.mandate_type
			 WHERE m.id = o.id AND upper_inf(m.validity)
			   AND (m.commune_code, m.constituency, m.validity, m.role) IS DISTINCT FROM
			       (s.commune_code, s.constituency, daterange(s.debut, NULL, '[)'), s.role)
			   AND NOT EXISTS (SELECT 1 FROM core.mandate x
			         WHERE x.person_id = m.person_id AND x.mandate_type = m.mandate_type
			           AND x.id <> m.id AND x.validity && daterange(s.debut, NULL, '[)'))`, false},
		// « Le RNE complète, il n'écrase pas » : rien n'est ajouté sur une
		// période qu'une source plus riche couvre déjà.
		{"ajouts", &b.Ajoutes, `
			INSERT INTO core.mandate
			  (person_id, mandate_type, commune_code, constituency, validity, role)
			SELECT s.person_id, s.mandate_type, s.commune_code, s.constituency,
			       daterange(s.debut, NULL, '[)'), s.role
			  FROM rne_src s
			 WHERE NOT EXISTS (SELECT 1 FROM core.mandate m
			         WHERE m.person_id = s.person_id AND m.mandate_type = s.mandate_type
			           AND m.validity && daterange(s.debut, NULL, '[)'))`, false},
	}
	for _, s := range steps {
		var args []any
		if s.cause {
			args = []any{CauseAbsentRNE}
		}
		res, err := tx.Exec(ctx, s.sql, args...)
		if err != nil {
			return b, fmt.Errorf("%s : %w", s.name, err)
		}
		if s.count != nil {
			*s.count = res.RowsAffected()
		}
	}
	return b, nil
}
