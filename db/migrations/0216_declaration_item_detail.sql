-- +goose Up

-- Ce que la déclaration d'intérêts dit de chaque élément, au-delà du libellé
-- et des montants annuels : ses dates, et pour une participation financière le
-- nombre de parts, la part du capital et la valeur déclarée. element regroupe
-- les lignes (une par année de rémunération) qui viennent du même élément de
-- la déclaration. Les valeurs sont gardées en texte, telles que déclarées.
ALTER TABLE core.declaration_item
  ADD COLUMN element integer,
  ADD COLUMN date_debut text,
  ADD COLUMN date_fin text,
  ADD COLUMN parts text,
  ADD COLUMN capital_detenu text,
  ADD COLUMN evaluation text;

-- +goose Down
ALTER TABLE core.declaration_item
  DROP COLUMN element,
  DROP COLUMN date_debut,
  DROP COLUMN date_fin,
  DROP COLUMN parts,
  DROP COLUMN capital_detenu,
  DROP COLUMN evaluation;
