-- +goose Up
-- The JSON of the pages that are rendered on the fly, built by Postgres from
-- plain views: ballots, municipalities (and, in 0218, companies and shareholders).
--
-- One row = one entity = the content of one JSON object in the object store
-- (fpctl export json). The views are NOT materialized: an export reads the
-- current state of the tables, so it cannot publish stale data. The cost is
-- carried by indexes on the source tables, measured with EXPLAIN ANALYZE. The
-- one exception is mv.commune_median_taille (45 rows, defined before the
-- municipality view), refreshed with the other mv.* by the ingestion.
--
-- They carry FACTS ONLY. Labels ("adopted"), percentages, short titles,
-- thresholds, number formats and addresses are derived at read time, in Go
-- (internal/sitegen/json_views.go), so the static page and the page rendered
-- on the fly share the same presentation code.

CREATE SCHEMA IF NOT EXISTS export;

-- Neighbours of a ballot in the same institution, by date then number.
CREATE INDEX IF NOT EXISTS scrutin_institution_ordre_idx
    ON core.scrutin (institution, date_seance DESC, numero DESC, id DESC);

CREATE VIEW export.legislative_file AS
SELECT d.id AS dossier_id,
       jsonb_build_object(
         'slug', d.slug, 'title', d.titre,
         'an_path', coalesce(d.titre_chemin, ''), 'senate_path', coalesce(d.senat_chemin, ''),
         'government', coalesce(fa.government, false),
         'initiators', coalesce(fa.initiators, '[]'::jsonb),
         'texts', coalesce(tx.texts, '[]'::jsonb),
         'promulgation', (SELECT jsonb_build_object(
                                   'law_code', dp.code_loi,
                                   'journal_date', coalesce(to_char(dp.date_jo, 'DD/MM/YYYY'), ''),
                                   'promulgation_date', coalesce(to_char(dp.date_promulgation, 'DD/MM/YYYY'), ''),
                                   'journal_text_id', dp.jo_texte_id)
                            FROM core.dossier_promulgation dp WHERE dp.dossier_id = d.id LIMIT 1)
       ) AS legislative_file
  FROM core.dossier d
  LEFT JOIN LATERAL (
    SELECT bool_or(y.role = 'GOUVERNEMENT') AS government,
           jsonb_agg(jsonb_build_object('name', y.name, 'slug', y.slug) ORDER BY y.rn)
             FILTER (WHERE y.role <> 'GOUVERNEMENT' AND y.rn <= 12) AS initiators
      FROM (SELECT x.*, row_number() OVER (PARTITION BY (x.role = 'GOUVERNEMENT')
                                           ORDER BY x.rang NULLS LAST, x.id) AS rn
              FROM (SELECT a.role, a.rang, a.id,
                           coalesce(p.given_name || ' ' || p.family_name, o.name, '') AS name,
                           coalesce(p.slug, '') AS slug
                      FROM core.dossier_author a
                      LEFT JOIN core.person p ON p.id = a.person_id
                      LEFT JOIN core.organization o ON o.id = a.organization_id
                     WHERE a.dossier_id = d.id) x
             WHERE x.name <> '') y) fa ON true
  LEFT JOIN LATERAL (
    SELECT jsonb_agg(jsonb_build_object(
             'kind', t.kind, 'title', t.titre,
             'filed_on', coalesce(to_char(t.date_depot, 'DD/MM/YYYY'), ''),
             'government', coalesce(ta.government, false),
             'authors', coalesce(ta.authors, '[]'::jsonb)) ORDER BY t.date_depot NULLS LAST, t.id) AS texts
      FROM core.texte t
      LEFT JOIN LATERAL (
        SELECT bool_or(y.role = 'GOUVERNEMENT') AS government,
               jsonb_agg(y.name ORDER BY y.rn) FILTER (WHERE y.role <> 'GOUVERNEMENT' AND y.rn <= 8) AS authors
          FROM (SELECT x.*, row_number() OVER (PARTITION BY (x.role = 'GOUVERNEMENT')
                                               ORDER BY x.rang NULLS LAST, x.id) AS rn
                  FROM (SELECT a.role, a.rang, a.id,
                               coalesce(p.given_name || ' ' || p.family_name, o.name, '') AS name
                          FROM core.texte_author a
                          LEFT JOIN core.person p ON p.id = a.person_id
                          LEFT JOIN core.organization o ON o.id = a.organization_id
                         WHERE a.texte_id = t.id) x
                 WHERE x.name <> '') y) ta ON true
     WHERE t.dossier_id = d.id) tx ON true;
COMMENT ON VIEW export.legislative_file IS 'The legislative file behind a ballot: texts, authors, initiators, promulgated law. Facts only: no labels or addresses.';

-- The persons who appear in roll calls: one dictionary for all ballots (a few
-- thousand rows). A roll-call line refers to a person by id.
CREATE VIEW export.person AS
SELECT p.id, p.slug, p.family_name || ', ' || p.given_name AS name
  FROM core.person p
 WHERE EXISTS (SELECT 1 FROM mv.scrutin_vote_nominal n WHERE n.person_id = p.id);
COMMENT ON VIEW export.person IS 'Persons who appear in roll calls, with their id, slug and "Family, Given" name.';

CREATE VIEW export.people AS
SELECT jsonb_agg(jsonb_build_array(id, slug, name) ORDER BY id) AS doc
  FROM export.person;
COMMENT ON VIEW export.people IS 'people.json: [[id, slug, name], ...] for every person of a roll call.';

-- A ballot, complete: the page model and the roll call. Per-ballot work is done
-- by LATERAL subqueries that use the indexes on (scrutin_id, ...), so that
-- "WHERE slug = $1" reads only that ballot, and a full export is one pass.
CREATE VIEW export.ballot AS
SELECT s.slug,
       jsonb_build_object(
         'ballot', jsonb_build_object(
            'id', s.id, 'slug', s.slug, 'number', coalesce(s.numero, ''), 'object', s.objet,
            'date', to_char(s.date_seance, 'DD/MM/YYYY'), 'institution', s.institution::text,
            'vote_type', coalesce(s.type_vote, ''), 'result', coalesce(s.resultat, ''),
            'source_uid', s.source_uid,
            'for', coalesce(s.nb_pour, 0), 'against', coalesce(s.nb_contre, 0),
            'abstentions', coalesce(s.nb_abstentions, 0),
            'legislature', coalesce(l.numero, 0)),
         'groups', coalesce(gr.groups, '[]'::jsonb),
         'legislative_file', jf.legislative_file,
         'exposed', ex.exposed,
         'previous', pv.link,
         'next', nx.link,
         'n_votes', coalesce(v.n, 0),
         'vote_groups', coalesce(v.groups, '[]'::jsonb),
         'votes', coalesce(v.votes, '[]'::jsonb)
       ) AS doc
  FROM core.scrutin s
  LEFT JOIN core.legislature l ON l.id = s.legislature_id
  LEFT JOIN export.legislative_file jf ON jf.dossier_id = s.dossier_id
  LEFT JOIN LATERAL (
    SELECT jsonb_agg(jsonb_build_object('name', x.name, 'slug', x.slug, 'for', x.n_for, 'against', x.n_against,
                                        'abstain', x.n_abstain, 'absent', x.n_absent) ORDER BY x.name) AS groups
      FROM (SELECT organisation_nom AS name, min(organisation_slug) AS slug,
                   coalesce(sum(nombre_votes) FILTER (WHERE position = 'FOR'), 0)::int      AS n_for,
                   coalesce(sum(nombre_votes) FILTER (WHERE position = 'AGAINST'), 0)::int  AS n_against,
                   coalesce(sum(nombre_votes) FILTER (WHERE position = 'ABSTAIN'), 0)::int  AS n_abstain,
                   coalesce(sum(nombre_votes) FILTER (WHERE position NOT IN ('FOR','AGAINST','ABSTAIN')), 0)::int AS n_absent
              FROM mv.scrutin_groupe_vote g WHERE g.scrutin_id = s.id GROUP BY organisation_nom) x) gr ON true
  LEFT JOIN LATERAL (
    SELECT jsonb_build_object('lead', e.chapeau, 'full', e.integral, 'url', e.url, 'n_chars', e.n_caracteres) AS exposed
      FROM core.texte_expose e JOIN core.texte t ON t.id = e.texte_id
     WHERE t.dossier_id = s.dossier_id
     ORDER BY t.date_depot NULLS LAST, t.id LIMIT 1) ex ON s.dossier_id IS NOT NULL
  LEFT JOIN LATERAL (
    SELECT jsonb_build_object('slug', p.slug, 'object', p.objet) AS link
      FROM core.scrutin p
     WHERE p.institution = s.institution
       AND (p.date_seance, p.numero, p.id) < (s.date_seance, s.numero, s.id)
     ORDER BY p.date_seance DESC, p.numero DESC, p.id DESC LIMIT 1) pv ON true
  LEFT JOIN LATERAL (
    SELECT jsonb_build_object('slug', p.slug, 'object', p.objet) AS link
      FROM core.scrutin p
     WHERE p.institution = s.institution
       AND (p.date_seance, p.numero, p.id) > (s.date_seance, s.numero, s.id)
     ORDER BY p.date_seance, p.numero, p.id LIMIT 1) nx ON true
  LEFT JOIN LATERAL (
    -- Roll call: groups in order of first appearance, one line per voter,
    -- [person id, group index, position, correction]; positions 1 for, 2 against,
    -- 3 abstain, 4 absent, 5 non-voting.
    WITH ord AS (
      SELECT n.person_id, n.organisation_nom AS g, n."position" AS pos, n.rectifiee,
             row_number() OVER (ORDER BY n.person_family_name, n.person_given_name, n.person_slug) AS rn
        FROM mv.scrutin_vote_nominal n WHERE n.scrutin_id = s.id),
    gi AS (
      SELECT g, (row_number() OVER (ORDER BY min(rn)) - 1)::int AS idx FROM ord GROUP BY g)
    SELECT count(*)::int AS n,
           (SELECT jsonb_agg(g ORDER BY idx) FROM gi) AS groups,
           jsonb_agg(jsonb_build_array(
             ord.person_id, gi.idx,
             CASE ord.pos WHEN 'FOR' THEN 1 WHEN 'AGAINST' THEN 2 WHEN 'ABSTAIN' THEN 3
                          WHEN 'ABSENT' THEN 4 WHEN 'NON_VOTING' THEN 5 ELSE 0 END,
             ord.rectifiee::int) ORDER BY ord.rn) AS votes
      FROM ord JOIN gi USING (g)) v ON true;
COMMENT ON VIEW export.ballot IS 'A ballot, complete: page model (ballot, groups, legislative file, statement of reasons, neighbours) and roll call.';

-- Medians of the per-inhabitant finance indicators, by municipality size tier.
-- A median needs every value of the tier (284,000 indicator rows), so the plain
-- view below would recompute them for each single municipality read (1.7 s).
-- This is the one materialized object of the export: 45 rows (5 tiers x 9
-- indicators), refreshed with the other mv.* by the ingestion and the build
-- (internal/matview, entry "commune_median_taille" - keep both SELECTs equal).
-- Tiers: 0 under 500 inhabitants, 1 under 2,000, 2 under 10,000, 3 under
-- 50,000, 4 above. The population is the municipal population of the latest
-- COG, else the OFGL one, else 0.
CREATE MATERIALIZED VIEW mv.commune_median_taille AS
  WITH c AS (
    SELECT c.code_insee AS code,
           coalesce(c.population_municipale, p.value::int, 0) AS pop
      FROM ref.commune c
      LEFT JOIN mv.commune_indicator_dernier p
             ON p.commune_code = c.code_insee AND p.indicator_code = 'ofgl.population_totale'
     WHERE c.cog_millesime = (SELECT max(cog_millesime) FROM ref.commune)),
  ct AS (
    SELECT code,
           CASE WHEN pop < 500 THEN 0 WHEN pop < 2000 THEN 1 WHEN pop < 10000 THEN 2
                WHEN pop < 50000 THEN 3 ELSE 4 END AS tier
      FROM c)
  SELECT ct.tier, d.indicator_code,
         (array_agg(d.value::float8 ORDER BY d.value::float8))[count(*) / 2 + 1] AS median,
         count(*)::int AS n
    FROM mv.commune_indicator_dernier d JOIN ct ON ct.code = d.commune_code
   WHERE d.indicator_code LIKE 'ofgl.%\_par\_hab'
   GROUP BY ct.tier, d.indicator_code;

CREATE UNIQUE INDEX commune_median_taille_pk ON mv.commune_median_taille (tier, indicator_code);

COMMENT ON MATERIALIZED VIEW mv.commune_median_taille IS
  'Median of each per-inhabitant finance indicator by municipality size tier (export.municipality).';

CREATE VIEW export.municipality AS
WITH c AS (
  SELECT c.code_insee AS code, c.nom AS name, c.code_departement AS dept, c.code_region AS region,
         coalesce(c.population_municipale, p.value::int, 0) AS pop
    FROM ref.commune c
    LEFT JOIN mv.commune_indicator_dernier p
           ON p.commune_code = c.code_insee AND p.indicator_code = 'ofgl.population_totale'
   WHERE c.cog_millesime = (SELECT max(cog_millesime) FROM ref.commune)),
ct AS (
  SELECT code, name, dept, region, pop,
         CASE WHEN pop < 500 THEN 0 WHEN pop < 2000 THEN 1 WHEN pop < 10000 THEN 2
              WHEN pop < 50000 THEN 3 ELSE 4 END AS tier
    FROM c),
fv AS (
  SELECT ct.code, ct.tier, d.indicator_code, d.period_year, d.value::float8 AS v
    FROM mv.commune_indicator_dernier d JOIN ct ON ct.code = d.commune_code
   WHERE d.indicator_code LIKE 'ofgl.%\_par\_hab'),
fin AS (
  SELECT fv.code, max(fv.period_year) AS year,
         jsonb_agg(jsonb_build_object('code', fv.indicator_code, 'value', fv.v, 'median', fm.median)
                   ORDER BY fv.indicator_code)
           FILTER (WHERE fv.indicator_code IN ('ofgl.fonctionnement_par_hab', 'ofgl.investissement_par_hab',
                                               'ofgl.dette_par_hab', 'ofgl.epargne_brute_par_hab',
                                               'ofgl.masse_salariale_par_hab')) AS lines
    FROM fv JOIN mv.commune_median_taille fm ON fm.tier = fv.tier AND fm.indicator_code = fv.indicator_code
   GROUP BY fv.code),
sec AS (
  SELECT dd.commune_code AS code, max(dd.annee) AS year,
         jsonb_agg(jsonb_build_object('code', dd.indicateur_code, 'count', coalesce(dd.nombre, 0),
                                      'rate', coalesce(dd.taux_pour_mille, 0)::float8, 'published', dd.diffuse)
                   ORDER BY dd.indicateur_code) AS lines
    FROM mv.commune_delinquance_dernier dd GROUP BY dd.commune_code),
ml0 AS (
  SELECT l.commune_code, l.tour, l.libelle, l.nuance_code, l.voix, l.sieges_cm,
         sum(l.voix) OVER (PARTITION BY l.commune_code, l.tour) AS total
    FROM core.municipal_list l
   WHERE l.scrutin_annee = (SELECT max(scrutin_annee) FROM core.municipal_list)),
ml AS (
  SELECT commune_code AS code, tour,
         jsonb_agg(jsonb_build_object('label', libelle, 'nuance', coalesce(nuance_code, ''),
                                      'votes', coalesce(voix, 0), 'seats', coalesce(sieges_cm, 0),
                                      'share', 100.0 * coalesce(voix, 0) / nullif(total, 0))
                   ORDER BY coalesce(voix, 0) DESC, libelle, nuance_code) AS list
    FROM ml0
   GROUP BY commune_code, tour),
mt AS (
  SELECT code, jsonb_object_agg('round' || tour, list) AS rounds FROM ml GROUP BY code),
el AS (
  SELECT m.commune_code AS code,
         (array_agg(jsonb_build_object('name', p.given_name || ' ' || p.family_name, 'slug', p.slug,
                                       'since', to_char(lower(m.validity), 'DD/MM/YYYY'))
                    ORDER BY m.id DESC) FILTER (WHERE m.mandate_type = 'MAIRE'))[1] AS mayor,
         coalesce(jsonb_agg(jsonb_build_object('name', p.given_name || ' ' || p.family_name, 'slug', p.slug,
                                               'role', coalesce(m.role, ''),
                                               'since', to_char(lower(m.validity), 'DD/MM/YYYY'))
                            ORDER BY m.id)
                  FILTER (WHERE m.mandate_type = 'CONSEILLER_MUNICIPAL' AND lower(coalesce(m.role, '')) <> 'maire'),
                  '[]'::jsonb) AS councillors
    FROM core.mandate m JOIN core.person p ON p.id = m.person_id
   WHERE m.mandate_type IN ('MAIRE', 'CONSEILLER_MUNICIPAL')
     AND m.commune_code IS NOT NULL AND upper(m.validity) IS NULL
   GROUP BY m.commune_code)
SELECT ct.code,
       jsonb_build_object(
         'code', ct.code, 'name', ct.name, 'population', ct.pop, 'dept', ct.dept, 'region', ct.region,
         'mayor', el.mayor,
         'councillors', coalesce(el.councillors, '[]'::jsonb),
         'finances', CASE WHEN fin.lines IS NULL THEN NULL
                          ELSE jsonb_build_object('year', fin.year, 'lines', fin.lines) END,
         'safety', CASE WHEN sec.lines IS NULL THEN NULL
                        ELSE jsonb_build_object('year', sec.year, 'lines', sec.lines) END,
         'elections', coalesce(mt.rounds, '{}'::jsonb),
         'associations', coalesce(a.nombre_associations, 0)
       ) AS doc
  FROM ct
  LEFT JOIN el  ON el.code = ct.code
  LEFT JOIN fin ON fin.code = ct.code
  LEFT JOIN sec ON sec.code = ct.code
  LEFT JOIN mt  ON mt.code = ct.code
  LEFT JOIN mv.commune_association_count a ON a.commune_code = ct.code;
COMMENT ON VIEW export.municipality IS 'The page of a municipality, facts only: council, municipal elections, finances with size-tier medians, recorded offences, associations. Addresses, the situation map and sponsorships come from the site build (dressing), not from the database.';

-- +goose Down
DROP VIEW IF EXISTS export.municipality, export.ballot, export.people, export.person, export.legislative_file;
DROP MATERIALIZED VIEW IF EXISTS mv.commune_median_taille;
DROP INDEX IF EXISTS core.scrutin_institution_ordre_idx;
DROP SCHEMA IF EXISTS export;
