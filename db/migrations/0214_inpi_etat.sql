-- L'état que décrit une fiche d'entreprise : le stock diffusé par fichier est
-- plus ancien que les fiches reçues une à une, il ne doit pas les écraser.

-- +goose Up
ALTER TABLE inpi.entreprise ADD COLUMN etat_au date NOT NULL DEFAULT current_date;

-- +goose Down
ALTER TABLE inpi.entreprise DROP COLUMN etat_au;
