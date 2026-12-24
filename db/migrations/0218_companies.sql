-- +goose Up
-- Shareholders of companies, normalized, and the JSON views of the company and
-- shareholder pages.
--
-- A shareholder is a LEGAL ENTITY (company, State, public body, fund) named in a
-- public declaration of the company. Natural persons are not recorded here: the
-- kind column has no value for them, on purpose. Each shareholder has an
-- internal id, a slug (the page address) and, when the declaration names the
-- legal entity unambiguously, its SIREN, so that its own company page can be
-- linked. Each holding is dated and carries its source.

CREATE TABLE core.shareholder (
    id      bigserial PRIMARY KEY,
    slug    text NOT NULL UNIQUE,
    name    text NOT NULL,
    kind    text NOT NULL CHECK (kind IN ('COMPANY', 'STATE', 'PUBLIC_BODY', 'FUND', 'GROUP')),
    siren   text UNIQUE CHECK (siren ~ '^[0-9]{9}$'),
    lei     text,
    country text CHECK (country ~ '^[A-Z]{2}$'),
    note    text
);

CREATE TABLE core.shareholding (
    id            bigserial PRIMARY KEY,
    company_siren text   NOT NULL CHECK (company_siren ~ '^[0-9]{9}$'),
    shareholder_id bigint NOT NULL REFERENCES core.shareholder(id),
    as_of         date   NOT NULL,
    pct_capital   numeric(6,3) CHECK (pct_capital BETWEEN 0 AND 100),
    pct_votes     numeric(6,3) CHECK (pct_votes BETWEEN 0 AND 100),
    basis         text   NOT NULL CHECK (basis IN ('DECLARED', 'THRESHOLD_CROSSING', 'REGISTER')),
    source_label  text   NOT NULL,
    source_url    text   NOT NULL,
    UNIQUE (company_siren, shareholder_id, as_of),
    CHECK (pct_capital IS NOT NULL OR pct_votes IS NOT NULL)
);
CREATE INDEX shareholding_shareholder_idx ON core.shareholding (shareholder_id);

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

-- +goose Down
DROP VIEW IF EXISTS export.shareholder, export.company, export.company_scope;
DROP TABLE IF EXISTS core.shareholding, core.shareholder;
