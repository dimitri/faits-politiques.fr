-- Répertoire des représentants d'intérêts (HATVP).
--
-- Les organisations qui déclarent des actions de représentation d'intérêts
-- auprès des responsables publics : leurs dirigeants et collaborateurs, les
-- clients pour qui elles agissent, les dépenses déclarées par exercice (des
-- tranches, jamais des montants exacts) et chaque action déclarée (objet,
-- types de responsables publics visés, décisions concernées).

-- +goose Up
CREATE TABLE core.representant_interet (
  type_identifiant    text NOT NULL,      -- SIREN, RNA ou HATVP
  identifiant         text NOT NULL,
  siren               text,               -- quand l'identifiant est un SIREN
  denomination        text NOT NULL,
  categorie_code      text,
  categorie           text,
  ville               text,
  pays                text,
  premiere_publication date,
  secteurs            text[] NOT NULL DEFAULT '{}',
  niveaux             text[] NOT NULL DEFAULT '{}',
  document_id         bigint NOT NULL REFERENCES raw.document(id),
  PRIMARY KEY (type_identifiant, identifiant)
);
CREATE INDEX representant_interet_siren_idx ON core.representant_interet (siren);

CREATE TABLE core.representant_personne (
  type_identifiant text NOT NULL,
  identifiant      text NOT NULL,
  role             text NOT NULL CHECK (role IN ('DIRIGEANT', 'COLLABORATEUR')),
  rang             integer NOT NULL,
  civilite         text,
  nom              text NOT NULL,
  prenom           text,
  fonction         text,
  PRIMARY KEY (type_identifiant, identifiant, role, rang),
  FOREIGN KEY (type_identifiant, identifiant) REFERENCES core.representant_interet ON DELETE CASCADE
);

CREATE TABLE core.representant_client (
  type_identifiant    text NOT NULL,
  identifiant         text NOT NULL,
  rang                integer NOT NULL,
  denomination        text NOT NULL,
  client_identifiant  text,
  ancien              boolean NOT NULL DEFAULT false,
  PRIMARY KEY (type_identifiant, identifiant, rang),
  FOREIGN KEY (type_identifiant, identifiant) REFERENCES core.representant_interet ON DELETE CASCADE
);

CREATE TABLE core.representant_exercice (
  type_identifiant  text NOT NULL,
  identifiant       text NOT NULL,
  exercice_id       bigint NOT NULL,
  date_debut        date,
  date_fin          date,
  montant_depense   text,        -- tranche publiée
  chiffre_affaires  text,        -- tranche publiée
  nombre_salaries   numeric,     -- employés affectés, en équivalent temps plein
  nombre_activites  integer,
  PRIMARY KEY (type_identifiant, identifiant, exercice_id),
  FOREIGN KEY (type_identifiant, identifiant) REFERENCES core.representant_interet ON DELETE CASCADE
);

CREATE TABLE core.representant_activite (
  type_identifiant  text NOT NULL,
  identifiant       text NOT NULL,
  exercice_id       bigint NOT NULL,
  fiche             text NOT NULL,
  objet             text,
  domaines          text[] NOT NULL DEFAULT '{}',
  responsables      text[] NOT NULL DEFAULT '{}',  -- catégories de responsables publics visés
  decisions         text[] NOT NULL DEFAULT '{}',
  actions           text[] NOT NULL DEFAULT '{}',
  tiers             text[] NOT NULL DEFAULT '{}',  -- pour qui l'action est menée
  PRIMARY KEY (type_identifiant, identifiant, exercice_id, fiche),
  FOREIGN KEY (type_identifiant, identifiant) REFERENCES core.representant_interet ON DELETE CASCADE
);

-- +goose Down
DROP TABLE core.representant_activite;
DROP TABLE core.representant_exercice;
DROP TABLE core.representant_client;
DROP TABLE core.representant_personne;
DROP TABLE core.representant_interet;
