-- Le texte des actes déposés au registre, page par page, et les noms qu'on y
-- repère. Ces pages portent des données personnelles : elles restent dans le
-- schéma inpi, que le site ne lit pas.

-- +goose Up
CREATE TABLE inpi.acte (
    id         text PRIMARY KEY,               -- nom du fichier, sans .pdf
    siren      text NOT NULL,
    date_depot date,
    pages      integer NOT NULL,
    sha256     text NOT NULL,
    lu_le      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON inpi.acte (siren);

CREATE TABLE inpi.acte_page (
    acte_id   text NOT NULL REFERENCES inpi.acte(id) ON DELETE CASCADE,
    page      integer NOT NULL,
    methode   text NOT NULL CHECK (methode IN ('texte', 'ocr')),
    confiance real,                            -- moyenne Tesseract, sur 100
    texte     text NOT NULL,
    recherche tsvector GENERATED ALWAYS AS (to_tsvector('french', texte)) STORED,
    PRIMARY KEY (acte_id, page)
);
CREATE INDEX ON inpi.acte_page USING gin (recherche);

-- Une mention est une piste : un nom lu sur une page, jamais un lien établi.
CREATE TABLE inpi.acte_mention (
    acte_id text NOT NULL,
    page    integer NOT NULL,
    genre   text NOT NULL CHECK (genre IN ('societe', 'personne')),
    cle     text NOT NULL,                     -- SIREN, ou prénom et nom normalisés
    libelle text NOT NULL,
    PRIMARY KEY (acte_id, page, genre, cle),
    FOREIGN KEY (acte_id, page) REFERENCES inpi.acte_page (acte_id, page) ON DELETE CASCADE
);
CREATE INDEX ON inpi.acte_mention (genre, cle);

-- +goose Down
DROP TABLE inpi.acte_mention, inpi.acte_page, inpi.acte;
