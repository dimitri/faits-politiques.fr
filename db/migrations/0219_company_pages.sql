-- +goose Up
-- A page for every company the database cites, saying why it is cited, and a
-- page for the officers of these companies.
--
-- The officer pages carry natural persons (INPI register: no prospecting, no
-- indexing by third parties). They hold the name, the functions, the companies
-- and the mandates of the matched official, nothing else: no birth date, no
-- address. Auditors are not officers and are left out. The pages are rendered
-- on demand with noindex.

-- People who objected to having a page. Identified by the same key as
-- inpi.personne, which survives a reload of the register.
CREATE TABLE inpi.page_opposition (
    nom            text NOT NULL,
    prenom         text NOT NULL,
    mois_naissance text NOT NULL,
    added_on       date NOT NULL DEFAULT current_date,
    PRIMARY KEY (nom, prenom, mois_naissance)
);

CREATE INDEX IF NOT EXISTS marche_public_cible_siren_idx ON core.marche_public_cible (siren);

-- The companies the database cites somewhere. Only legal entities a register
-- knows: SIRENE (where our copy holds no natural person) or the business
-- register. A SIREN unknown to both is a sole trader, a natural person whose
-- wish not to be disclosed cannot be checked, or a typing error. Companies
-- marked as not to be disclosed ("[ND]") have no page either.
-- Keep equal to the entry "company_cited" of internal/matview.
CREATE MATERIALIZED VIEW mv.company_cited AS
  WITH cited AS (
    SELECT siren FROM core.entreprise_comptes
    UNION SELECT siren FROM core.aide_nominative WHERE siren ~ '^[0-9]{9}$'
    UNION SELECT siren FROM core.representant_interet WHERE siren ~ '^[0-9]{9}$'
    UNION SELECT siren FROM core.marche_public_cible WHERE siren ~ '^[0-9]{9}$'
    UNION SELECT siren FROM core.marche_numerique WHERE siren ~ '^[0-9]{9}$'
    UNION SELECT siren FROM core.filiale_groupe_etranger
    UNION SELECT left(titulaire_siret, 9) FROM core.public_contract WHERE titulaire_siret ~ '^[0-9]{14}$'
    UNION SELECT siren FROM core.entreprise)
  SELECT c.siren
    FROM cited c
    LEFT JOIN ref.unite_legale u ON u.siren = c.siren
    LEFT JOIN inpi.entreprise i ON i.siren = c.siren
   WHERE (u.siren IS NOT NULL OR (i.siren IS NOT NULL AND i.forme_juridique <> '1000'))
     AND coalesce(u.denomination, '') NOT LIKE '%[ND]%'
     AND coalesce(i.denomination, '') NOT LIKE '%[ND]%';

CREATE UNIQUE INDEX ON mv.company_cited (siren);

-- Who has a page, for now: public persons only. That is an officer of a cited
-- company (current office, other than auditor) matched to someone who holds or
-- held a political mandate.
--
-- The match (inpi.lien_elu) is family name, first given name and birth month:
-- it can join two different people. Against officials whose birth month is
-- deliberately shifted, it yields 2.3 % of coincidences over all matches, and
-- about 8 % among common names. A page therefore also needs a name borne by at
-- most three people of the business register, unless the mandate is national
-- (where coincidences are below 1 %). Estimated false matches: below 0.5 %.
-- Keep equal to the entry "officer_scope" of internal/matview.
CREATE MATERIALIZED VIEW mv.officer_scope AS
  WITH officer AS (
    SELECT DISTINCT p.id, p.nom, p.prenom, p.nom_usage
      FROM mv.company_cited c
      JOIN inpi.mandat_social m ON m.siren = c.siren
      JOIN inpi.personne p ON p.id = m.personne_id
     WHERE m.actif IS DISTINCT FROM false
       AND m.role_code NOT IN ('71', '72')
       AND p.mois_naissance <> ''
       AND p.libelle NOT LIKE '%[ND]%'
       AND NOT EXISTS (SELECT 1 FROM inpi.page_opposition o
                        WHERE (o.nom, o.prenom, o.mois_naissance) = (p.nom, p.prenom, p.mois_naissance))),
  -- Two elected officials for one officer: no page, we cannot tell which.
  link AS (
    SELECT personne_id, min(person_id) AS person_id
      FROM inpi.lien_elu GROUP BY personne_id HAVING count(*) = 1)
  SELECT o.id AS personne_id, e.id AS person_id
    FROM officer o
    JOIN link l ON l.personne_id = o.id
    JOIN core.person e ON e.id = l.person_id AND e.death_date IS NULL
   WHERE EXISTS (SELECT 1 FROM core.mandate m
                  WHERE m.person_id = e.id
                    AND m.mandate_type IN ('DEPUTE', 'SENATEUR', 'MINISTRE', 'DEPUTE_EUROPEEN', 'PRESIDENT_REPUBLIQUE'))
      OR greatest((SELECT count(*) FROM inpi.personne h WHERE h.nom = o.nom AND h.prenom = o.prenom),
                  (SELECT count(*) FROM inpi.personne h WHERE h.nom = nullif(o.nom_usage, '') AND h.prenom = o.prenom)) <= 3;

CREATE UNIQUE INDEX ON mv.officer_scope (personne_id);
-- The key of export.officer is the id as text.
CREATE INDEX ON mv.officer_scope ((personne_id::text));

DROP VIEW export.shareholder, export.company, export.company_scope;

CREATE VIEW export.company_scope AS
SELECT siren FROM mv.company_cited
UNION SELECT siren FROM core.entreprise
UNION SELECT company_siren FROM core.shareholding
UNION SELECT siren FROM core.shareholder WHERE siren IS NOT NULL;

-- The name of a company: ours, else the register's, else SIRENE's, else the
-- one a public contract gives, else its SIREN.
CREATE VIEW export.company_name AS
SELECT sc.siren,
       coalesce(e.nom, i.denomination, u.denomination,
                (SELECT pc.titulaire_nom FROM core.public_contract pc
                  WHERE pc.titulaire_siret >= sc.siren || '00000' AND pc.titulaire_siret <= sc.siren || '99999'
                    AND pc.titulaire_nom IS NOT NULL
                  ORDER BY pc.date_notification DESC NULLS LAST LIMIT 1),
                sc.siren) AS name
  FROM export.company_scope sc
  LEFT JOIN core.entreprise e ON e.siren = sc.siren
  LEFT JOIN inpi.entreprise i ON i.siren = sc.siren
  LEFT JOIN ref.unite_legale u ON u.siren = sc.siren;

CREATE VIEW export.company AS
SELECT n.siren,
       jsonb_build_object(
         'siren', n.siren,
         'name', n.name,
         'scope', e.portee,
         'lei', e.lei,
         'legal_category', u.categorie_juridique,
         'activity_code', u.activite_principale,
         'closed', coalesce(u.etat_administratif <> 'A', false),
         'size_category', u.categorie_entreprise,
         'created_on', to_char(coalesce(u.date_creation, i.date_creation), 'DD/MM/YYYY'),
         'accounts', coalesce(ac.accounts, '[]'::jsonb),
         'shareholders', coalesce(sh.rows, '[]'::jsonb),
         'holdings', coalesce(ho.rows, '[]'::jsonb),
         'contract_count', coalesce(pc.n, 0),
         'contracts', coalesce(pl.rows, '[]'::jsonb),
         'aid_count', coalesce(ad.n, 0),
         'aids', coalesce(al.rows, '[]'::jsonb),
         'lobby_register', EXISTS (SELECT 1 FROM core.representant_interet r WHERE r.siren = n.siren),
         'digital_contract_count', (SELECT count(*) FROM core.marche_numerique mn WHERE mn.siren = n.siren),
         'foreign_parents', coalesce(fp.rows, '[]'::jsonb),
         'officers', coalesce(od.rows, '[]'::jsonb),
         'corporate_officers', coalesce(oc.rows, '[]'::jsonb)
       ) AS doc
  FROM export.company_name n
  LEFT JOIN core.entreprise e ON e.siren = n.siren
  LEFT JOIN inpi.entreprise i ON i.siren = n.siren
  LEFT JOIN ref.unite_legale u ON u.siren = n.siren
  LEFT JOIN LATERAL (
    SELECT jsonb_agg(jsonb_build_object(
             'closing', to_char(c.date_cloture, 'DD/MM/YYYY'), 'type', c.type_bilan,
             'revenue', c.chiffre_affaires, 'ebitda', c.ebe, 'net_income', c.resultat_net)
           ORDER BY c.date_cloture DESC, c.type_bilan) AS accounts
      FROM (SELECT * FROM core.entreprise_comptes c0 WHERE c0.siren = n.siren
             ORDER BY c0.date_cloture DESC, c0.type_bilan LIMIT 6) c) ac ON true
  LEFT JOIN LATERAL (
    SELECT jsonb_agg(jsonb_build_object(
             'shareholder', jsonb_build_object('id', s.id, 'slug', s.slug, 'name', s.name, 'kind', s.kind,
                                               'siren', s.siren, 'country', s.country),
             'as_of', to_char(h.as_of, 'DD/MM/YYYY'), 'pct_capital', h.pct_capital, 'pct_votes', h.pct_votes,
             'basis', h.basis, 'source_label', h.source_label, 'source_url', h.source_url)
           ORDER BY h.as_of DESC, h.pct_capital DESC NULLS LAST, s.name) AS rows
      FROM core.shareholding h JOIN core.shareholder s ON s.id = h.shareholder_id
     WHERE h.company_siren = n.siren) sh ON true
  LEFT JOIN LATERAL (
    SELECT jsonb_agg(jsonb_build_object(
             'company', jsonb_build_object('siren', h.company_siren,
                                           'name', coalesce(ce.nom, ci.denomination, h.company_siren)),
             'as_of', to_char(h.as_of, 'DD/MM/YYYY'), 'pct_capital', h.pct_capital, 'pct_votes', h.pct_votes,
             'basis', h.basis, 'source_label', h.source_label, 'source_url', h.source_url)
           ORDER BY h.as_of DESC, h.pct_capital DESC NULLS LAST) AS rows
      FROM core.shareholder s
      JOIN core.shareholding h ON h.shareholder_id = s.id
      LEFT JOIN core.entreprise ce ON ce.siren = h.company_siren
      LEFT JOIN inpi.entreprise ci ON ci.siren = h.company_siren
     WHERE s.siren = n.siren) ho ON true
  LEFT JOIN LATERAL (
    SELECT count(*) AS n FROM core.public_contract x
     WHERE x.titulaire_siret >= n.siren || '00000' AND x.titulaire_siret <= n.siren || '99999') pc ON true
  LEFT JOIN LATERAL (
    SELECT jsonb_agg(jsonb_build_object(
             'date', to_char(x.date_notification, 'DD/MM/YYYY'), 'buyer', b.denomination,
             'subject', left(x.objet, 200), 'amount', x.montant, 'anomaly', x.montant_anomalie)
           ORDER BY x.date_notification DESC NULLS LAST, x.id DESC) AS rows
      FROM (SELECT * FROM core.public_contract x0
             WHERE x0.titulaire_siret >= n.siren || '00000' AND x0.titulaire_siret <= n.siren || '99999'
             ORDER BY x0.date_notification DESC NULLS LAST, x0.id DESC LIMIT 10) x
      LEFT JOIN ref.unite_legale b ON b.siren = left(x.acheteur_siret, 9)) pl ON true
  LEFT JOIN LATERAL (
    SELECT count(*) AS n FROM core.aide_nominative a WHERE a.siren = n.siren) ad ON true
  LEFT JOIN LATERAL (
    SELECT jsonb_agg(jsonb_build_object(
             'date', to_char(a.date_octroi, 'DD/MM/YYYY'), 'title', left(a.intitule, 200),
             'authority', a.autorite, 'amount', a.montant_nominal_eur)
           ORDER BY a.date_octroi DESC NULLS LAST, a.reference) AS rows
      FROM (SELECT * FROM core.aide_nominative a0 WHERE a0.siren = n.siren
             ORDER BY a0.date_octroi DESC NULLS LAST, a0.reference LIMIT 10) a) al ON true
  LEFT JOIN LATERAL (
    SELECT jsonb_agg(DISTINCT jsonb_build_object('group', f.groupe, 'country', f.pays_groupe)) AS rows
      FROM core.filiale_groupe_etranger f WHERE f.siren = n.siren) fp ON true
  LEFT JOIN LATERAL (
    SELECT jsonb_agg(jsonb_build_object('id', p.id, 'name', p.libelle, 'role', m.role_code,
                                        'has_page', os.personne_id IS NOT NULL)
           ORDER BY p.nom, p.prenom, m.role_code) AS rows
      FROM inpi.mandat_social m
      JOIN inpi.personne p ON p.id = m.personne_id
      LEFT JOIN mv.officer_scope os ON os.personne_id = p.id
     WHERE m.siren = n.siren AND m.actif IS DISTINCT FROM false AND m.role_code NOT IN ('71', '72')
       AND p.libelle NOT LIKE '%[ND]%'
       AND NOT EXISTS (SELECT 1 FROM inpi.page_opposition o
                        WHERE (o.nom, o.prenom, o.mois_naissance) = (p.nom, p.prenom, p.mois_naissance))) od ON true
  LEFT JOIN LATERAL (
    SELECT jsonb_agg(jsonb_build_object(
             'siren', m.dirigeante_siren, 'name', coalesce(m.dirigeante_nom, m.dirigeante_siren),
             'role', m.role_code, 'has_page', cp.siren IS NOT NULL)
           ORDER BY m.dirigeante_nom, m.role_code) AS rows
      FROM inpi.mandat_social m
      LEFT JOIN mv.company_cited cp ON cp.siren = m.dirigeante_siren
     WHERE m.siren = n.siren AND m.personne_id IS NULL AND m.actif IS DISTINCT FROM false
       AND m.role_code NOT IN ('71', '72')) oc ON true;
COMMENT ON VIEW export.company IS 'A company page, facts only: identity, why the database cites it (public contracts, aids, lobbying register), accounts, declared shareholders, holdings and current officers.';

CREATE VIEW export.shareholder AS
SELECT s.slug,
       jsonb_build_object(
         'id', s.id, 'slug', s.slug, 'name', s.name, 'kind', s.kind, 'siren', s.siren, 'lei', s.lei,
         'country', s.country, 'note', s.note,
         'has_company_page', s.siren IS NOT NULL,
         'holdings', coalesce(ho.rows, '[]'::jsonb)
       ) AS doc
  FROM core.shareholder s
  LEFT JOIN LATERAL (
    SELECT jsonb_agg(jsonb_build_object(
             'company', jsonb_build_object('siren', h.company_siren,
                                           'name', coalesce(ce.nom, ci.denomination, h.company_siren)),
             'as_of', to_char(h.as_of, 'DD/MM/YYYY'), 'pct_capital', h.pct_capital, 'pct_votes', h.pct_votes,
             'basis', h.basis, 'source_label', h.source_label, 'source_url', h.source_url)
           ORDER BY h.as_of DESC, h.pct_capital DESC NULLS LAST, ci.denomination) AS rows
      FROM core.shareholding h
      LEFT JOIN core.entreprise ce ON ce.siren = h.company_siren
      LEFT JOIN inpi.entreprise ci ON ci.siren = h.company_siren
     WHERE h.shareholder_id = s.id) ho ON true;
COMMENT ON VIEW export.shareholder IS 'A shareholder page: identity (internal id, slug, SIREN when known) and its dated holdings with their sources.';

CREATE VIEW export.officer AS
SELECT os.personne_id::text AS key,
       jsonb_build_object(
         'id', p.id, 'name', p.libelle,
         'elected', jsonb_build_object(
           'name', el.given_name || ' ' || el.family_name, 'slug', el.slug,
           'has_page', EXISTS (SELECT 1 FROM mv.person_actif a WHERE a.id = el.id)),
         'mandates', coalesce(md.rows, '[]'::jsonb),
         'offices', coalesce(f.rows, '[]'::jsonb),
         'other_companies', coalesce(ot.n, 0)
       ) AS doc
  FROM mv.officer_scope os
  JOIN inpi.personne p ON p.id = os.personne_id
  JOIN core.person el ON el.id = os.person_id
  LEFT JOIN LATERAL (
    SELECT jsonb_agg(jsonb_build_object(
             'type', m.mandate_type::text,
             'place', coalesce((SELECT c.nom FROM ref.commune c WHERE c.code_insee = m.commune_code
                                 ORDER BY c.cog_millesime DESC LIMIT 1), m.constituency),
             'from', to_char(lower(m.validity), 'DD/MM/YYYY'),
             -- The register no longer lists it: the upper bound is not a published end date.
             'to', CASE WHEN m.cause_fin IS DISTINCT FROM 'ABSENT_DU_RNE' THEN to_char(upper(m.validity), 'DD/MM/YYYY') END,
             'ended', upper(m.validity) IS NOT NULL)
           ORDER BY lower(m.validity) DESC, m.mandate_type) AS rows
      FROM core.mandate m
     WHERE m.person_id = el.id) md ON true
  LEFT JOIN LATERAL (
    SELECT jsonb_agg(jsonb_build_object('siren', x.siren, 'name', n.name, 'role', x.role_code)
           ORDER BY n.name, x.siren, x.role_code) AS rows
      FROM (SELECT DISTINCT m.siren, m.role_code
              FROM inpi.mandat_social m JOIN mv.company_cited c ON c.siren = m.siren
             WHERE m.personne_id = os.personne_id AND m.actif IS DISTINCT FROM false
               AND m.role_code NOT IN ('71', '72')) x
      LEFT JOIN LATERAL (
        SELECT coalesce(e.nom, i.denomination, u.denomination, x.siren) AS name
          FROM (SELECT x.siren AS siren) k
          LEFT JOIN core.entreprise e ON e.siren = k.siren
          LEFT JOIN inpi.entreprise i ON i.siren = k.siren
          LEFT JOIN ref.unite_legale u ON u.siren = k.siren) n ON true) f ON true
  LEFT JOIN LATERAL (
    SELECT count(DISTINCT m.siren) AS n
      FROM inpi.mandat_social m
     WHERE m.personne_id = os.personne_id AND m.actif IS DISTINCT FROM false
       AND m.role_code NOT IN ('71', '72')
       AND NOT EXISTS (SELECT 1 FROM mv.company_cited c WHERE c.siren = m.siren)) ot ON true
 -- An objection takes effect at the next export, even before the materialized
 -- view is refreshed.
 WHERE NOT EXISTS (SELECT 1 FROM inpi.page_opposition o
                    WHERE (o.nom, o.prenom, o.mois_naissance) = (p.nom, p.prenom, p.mois_naissance));
COMMENT ON VIEW export.officer IS 'The page of an officer matched to an elected official: name, the official''s mandates and the current offices in cited companies. No birth date, no address.';

-- +goose Down
DROP VIEW IF EXISTS export.officer, export.shareholder, export.company, export.company_name, export.company_scope;
DROP MATERIALIZED VIEW IF EXISTS mv.officer_scope, mv.company_cited;
DROP INDEX IF EXISTS core.marche_public_cible_siren_idx;
DROP TABLE IF EXISTS inpi.page_opposition;

-- The companies that have a page: the large groups already followed, plus every
-- company that appears in a shareholding, as the held company or as a
-- shareholder with a SIREN.
CREATE VIEW export.company_scope AS
SELECT siren FROM core.entreprise
UNION SELECT company_siren FROM core.shareholding
UNION SELECT siren FROM core.shareholder WHERE siren IS NOT NULL;

CREATE VIEW export.company AS
SELECT sc.siren,
       jsonb_build_object(
         'siren', sc.siren,
         'name', coalesce(e.nom, i.denomination, sc.siren),
         'scope', e.portee,
         'lei', e.lei,
         'legal_form', i.forme_juridique,
         'created_on', to_char(i.date_creation, 'DD/MM/YYYY'),
         'accounts', coalesce(ac.accounts, '[]'::jsonb),
         'shareholders', coalesce(sh.rows, '[]'::jsonb),
         'holdings', coalesce(ho.rows, '[]'::jsonb)
       ) AS doc
  FROM export.company_scope sc
  LEFT JOIN core.entreprise e ON e.siren = sc.siren
  LEFT JOIN inpi.entreprise i ON i.siren = sc.siren
  LEFT JOIN LATERAL (
    SELECT jsonb_agg(jsonb_build_object(
             'closing', to_char(c.date_cloture, 'DD/MM/YYYY'), 'type', c.type_bilan,
             'revenue', c.chiffre_affaires, 'ebitda', c.ebe, 'net_income', c.resultat_net)
           ORDER BY c.date_cloture DESC, c.type_bilan) AS accounts
      FROM (SELECT * FROM core.entreprise_comptes c0 WHERE c0.siren = sc.siren
             ORDER BY c0.date_cloture DESC, c0.type_bilan LIMIT 6) c) ac ON true
  LEFT JOIN LATERAL (
    SELECT jsonb_agg(jsonb_build_object(
             'shareholder', jsonb_build_object('id', s.id, 'slug', s.slug, 'name', s.name, 'kind', s.kind,
                                               'siren', s.siren, 'country', s.country),
             'as_of', to_char(h.as_of, 'DD/MM/YYYY'), 'pct_capital', h.pct_capital, 'pct_votes', h.pct_votes,
             'basis', h.basis, 'source_label', h.source_label, 'source_url', h.source_url)
           ORDER BY h.as_of DESC, h.pct_capital DESC NULLS LAST, s.name) AS rows
      FROM core.shareholding h JOIN core.shareholder s ON s.id = h.shareholder_id
     WHERE h.company_siren = sc.siren) sh ON true
  LEFT JOIN LATERAL (
    SELECT jsonb_agg(jsonb_build_object(
             'company', jsonb_build_object('siren', h.company_siren,
                                           'name', coalesce(ce.nom, ci.denomination, h.company_siren)),
             'as_of', to_char(h.as_of, 'DD/MM/YYYY'), 'pct_capital', h.pct_capital, 'pct_votes', h.pct_votes,
             'basis', h.basis, 'source_label', h.source_label, 'source_url', h.source_url)
           ORDER BY h.as_of DESC, h.pct_capital DESC NULLS LAST) AS rows
      FROM core.shareholder s
      JOIN core.shareholding h ON h.shareholder_id = s.id
      LEFT JOIN core.entreprise ce ON ce.siren = h.company_siren
      LEFT JOIN inpi.entreprise ci ON ci.siren = h.company_siren
     WHERE s.siren = sc.siren) ho ON true;
COMMENT ON VIEW export.company IS 'A company page, facts only: identity, latest accounts, declared shareholders over time, and the holdings it has in other companies.';

CREATE VIEW export.shareholder AS
SELECT s.slug,
       jsonb_build_object(
         'id', s.id, 'slug', s.slug, 'name', s.name, 'kind', s.kind, 'siren', s.siren, 'lei', s.lei,
         'country', s.country, 'note', s.note,
         'has_company_page', s.siren IS NOT NULL,
         'holdings', coalesce(ho.rows, '[]'::jsonb)
       ) AS doc
  FROM core.shareholder s
  LEFT JOIN LATERAL (
    SELECT jsonb_agg(jsonb_build_object(
             'company', jsonb_build_object('siren', h.company_siren,
                                           'name', coalesce(ce.nom, ci.denomination, h.company_siren)),
             'as_of', to_char(h.as_of, 'DD/MM/YYYY'), 'pct_capital', h.pct_capital, 'pct_votes', h.pct_votes,
             'basis', h.basis, 'source_label', h.source_label, 'source_url', h.source_url)
           ORDER BY h.as_of DESC, h.pct_capital DESC NULLS LAST, ci.denomination) AS rows
      FROM core.shareholding h
      LEFT JOIN core.entreprise ce ON ce.siren = h.company_siren
      LEFT JOIN inpi.entreprise ci ON ci.siren = h.company_siren
     WHERE h.shareholder_id = s.id) ho ON true;
COMMENT ON VIEW export.shareholder IS 'A shareholder page: identity (internal id, slug, SIREN when known) and its dated holdings with their sources.';

