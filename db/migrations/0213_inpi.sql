-- Registre national des entreprises (INPI) : qui dirige quoi.
--
-- Schéma à part, que la génération du site ne lit pas : ces lignes portent des
-- personnes (licence INPI : pas de prospection, pas d'indexation par des
-- tiers). On n'y garde que le nécessaire à une fiche : nom, premier prénom,
-- mois de naissance, fonction, société. Ni adresse, ni nationalité, ni lieu de
-- naissance.

-- +goose Up
CREATE SCHEMA inpi;

CREATE TABLE inpi.entreprise (
  siren           text PRIMARY KEY,
  denomination    text,
  forme_juridique text,
  date_creation   date,
  source          text NOT NULL CHECK (source IN ('registre', 'recherche')),
  maj             timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE inpi.personne (
  id              bigserial PRIMARY KEY,
  nom             text NOT NULL,       -- normalisé : capitales, sans accent
  prenom          text NOT NULL,       -- premier prénom, normalisé
  mois_naissance  text NOT NULL,       -- AAAA-MM, vide si non publié
  nom_usage       text NOT NULL DEFAULT '',
  libelle         text NOT NULL,       -- nom à afficher
  UNIQUE (nom, prenom, mois_naissance)
);
CREATE INDEX personne_usage_idx ON inpi.personne (nom_usage, prenom, mois_naissance) WHERE nom_usage <> '';

CREATE TABLE inpi.mandat_social (
  siren            text NOT NULL REFERENCES inpi.entreprise ON DELETE CASCADE,
  personne_id      bigint REFERENCES inpi.personne,
  dirigeante_siren text,               -- quand le dirigeant est une société
  dirigeante_nom   text,
  role_code        text NOT NULL DEFAULT '',
  qualite          text,
  actif            boolean,
  CHECK (personne_id IS NOT NULL OR dirigeante_siren IS NOT NULL OR dirigeante_nom IS NOT NULL)
);
CREATE INDEX mandat_social_siren_idx ON inpi.mandat_social (siren);
CREATE INDEX mandat_social_personne_idx ON inpi.mandat_social (personne_id);
CREATE INDEX mandat_social_dirigeante_idx ON inpi.mandat_social (dirigeante_siren) WHERE dirigeante_siren IS NOT NULL;

-- Rapprochement avec les élus du corpus : même nom (de naissance ou d'usage),
-- même premier prénom, même mois de naissance. Une possible identité, à
-- confirmer, jamais une certitude.
CREATE TABLE inpi.lien_elu (
  personne_id bigint NOT NULL REFERENCES inpi.personne ON DELETE CASCADE,
  person_id   bigint NOT NULL REFERENCES core.person ON DELETE CASCADE,
  PRIMARY KEY (personne_id, person_id)
);

-- Les fichiers déjà chargés, pour ne pas les relire.
CREATE TABLE inpi.fichier (
  nom      text PRIMARY KEY,
  taille   bigint NOT NULL,
  sha256   text NOT NULL,
  societes integer NOT NULL,
  charge   timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP SCHEMA inpi CASCADE;
