-- +goose Up
-- La TVA affectée aux collectivités (docs/tva-collectivites-donnees.md) :
-- l'agrégat « TVA » publié par l'OFGL, à côté de ceux que le même connecteur
-- charge déjà. Un indicateur de plus, pas un nouveau chargement.
INSERT INTO ref.indicator (code, label, unit, producer, formula, caveat, competence_code, comparable) VALUES
('ofgl.tva_par_hab','Fraction de TVA par habitant','EUR_PAR_HABITANT','OFGL',
 'fraction_de_tva / population_municipale',
 'Fraction d''un impôt national dont la loi fixe le montant et la répartition : la collectivité '
 'n''en vote ni le taux ni l''assiette. Ne pas la rapporter aux « impôts et taxes » d''un '
 'groupement, publiés nets des reversements de fiscalité et que la TVA peut dépasser. Les '
 'périmètres des niveaux se recouvrent : ne pas les additionner entre eux.',
 NULL, true);

-- +goose Down
DELETE FROM ref.indicator WHERE code = 'ofgl.tva_par_hab';
