-- Mandats terminés conservés (répertoire national des élus).
--
-- Le répertoire ne publie que les mandats en cours. Un mandat qui n'y figure
-- plus est désormais conservé et borné, avec cause_fin = 'ABSENT_DU_RNE' : la
-- borne haute de validity est alors la date de la publication qui ne le
-- mentionne plus (ou le début du mandat qui le suit), jamais une date de fin
-- publiée, et les pages ne l'affichent pas comme telle.
--
-- L'unicité par personne et par type de mandat local ne porte donc plus que sur
-- les mandats ouverts.

-- +goose Up
DROP INDEX core.mandate_rne_person_type_key;

CREATE UNIQUE INDEX mandate_rne_person_type_key
  ON core.mandate (person_id, mandate_type)
  WHERE mandate_type IN ('MAIRE', 'CONSEILLER_MUNICIPAL', 'CONSEILLER_COMMUNAUTAIRE',
                         'CONSEILLER_DEPARTEMENTAL', 'CONSEILLER_REGIONAL')
    AND upper_inf(validity);

COMMENT ON COLUMN core.mandate.cause_fin IS
  'ABSENT_DU_RNE : le mandat ne figure plus au répertoire national des élus. '
  'La borne haute de validity n''est alors pas une date de fin publiée.';

-- +goose Down
DELETE FROM core.mandate WHERE cause_fin = 'ABSENT_DU_RNE';

DROP INDEX core.mandate_rne_person_type_key;

CREATE UNIQUE INDEX mandate_rne_person_type_key
  ON core.mandate (person_id, mandate_type)
  WHERE mandate_type IN ('MAIRE', 'CONSEILLER_MUNICIPAL', 'CONSEILLER_COMMUNAUTAIRE',
                         'CONSEILLER_DEPARTEMENTAL', 'CONSEILLER_REGIONAL');
