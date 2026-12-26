DATABASE_URL ?= postgres://fp:fp@localhost:55432/fp?sslmode=disable
export DATABASE_URL

# Où `make install` publie le site construit — un répertoire hors de tout
# arbre Git (voir Caddyfile sur la machine de production : root * pointe ici,
# jamais sur un checkout). dépôt, worktrees et site publié sont trois choses
# distinctes ; un `git clean -fdx` dans l'un des deux premiers ne doit plus
# jamais pouvoir effacer le troisième.
DEPLOY_DIR ?= /var/www/faits-politiques.fr

.PHONY: db-up db-down db-image db-dump db-restore migrate ingest build test reset site man fpctl lint-delete-copy install export-json build-secondary staging

db-up:            ## démarre Postgres local
	docker compose up -d --wait db

db-down:
	docker compose down

# --- L'image PostgreSQL du projet ------------------------------------------
#
# Quatre extensions qu'aucune image publiée ne réunit : postgis (les contours
# dessinés par la base), vector (recherche par voisinage), rum (recherche de
# phrase avec positions) et unaccent (la configuration de recherche `fr`).
# Voir docker/postgres.Dockerfile.
#
# --network=host : sur cette machine, le réseau bridge de Docker n'a pas de DNS
# sortant — apt-get update y reste bloqué — alors que le réseau de l'hôte
# fonctionne. C'est une particularité locale, pas une exigence du Dockerfile :
# ailleurs, un `docker build` nu suffit.
db-image:         ## construit l'image PostgreSQL du projet
	docker build --network=host -f docker/postgres.Dockerfile \
		-t faits-politiques/postgres:17 .

# --- Sauvegarde et restauration --------------------------------------------
#
# Le répertoire de données de PostgreSQL N'EST PAS PORTABLE d'une image à
# l'autre : musl et glibc ne classent pas les chaînes de la même façon, donc les
# index ne sont pas dans le même ordre. Le passage se fait par un flux logique,
# jamais par copie du volume.
#
# pg_dump est celui du CONTENEUR, pas celui de l'hôte : l'archive doit être
# lisible par le pg_restore de la version cible.
db-dump: db-up    ## sauvegarde la base (format custom) dans db/dump/
	mkdir -p db/dump
	@# Pas de `time` : c'est un mot-clé de bash, et make lance ses recettes avec
	@# /bin/sh — dash sous Debian — où il n'existe pas. La durée est mesurée à la
	@# main, sur une seule ligne, chaque ligne de recette ayant son propre shell.
	@debut=$$(date +%s); \
	docker compose exec -T db pg_dump -Fc -U fp -d fp > db/dump/fp.dump && \
	echo "dump : $$(( $$(date +%s) - debut )) s"
	@ls -lh db/dump/fp.dump

# -j : la restauration se parallélise, à la différence du dump en format
# custom. L'essentiel du temps part dans la reconstruction des index, en
# particulier les deux GIN plein texte du corpus du Journal officiel.
#
# Le script d'extensions est REJOUÉ après la restauration. Le dump ne porte que
# les extensions de la base SOURCE : restaurer une base de l'ancienne image
# (sans vector ni rum) dans la nouvelle laissait ces deux extensions absentes,
# et DROP/CREATE DATABASE saute le script d'initialisation de l'image. Ses
# CREATE EXTENSION IF NOT EXISTS ignorent ce que le dump a déjà recréé et
# ajoutent le reste. Le rejouer AVANT pg_restore ferait échouer ses propres
# CREATE EXTENSION, qui n'ont pas de IF NOT EXISTS.
db-restore: db-up ## restaure db/dump/fp.dump dans la base courante
	docker compose exec -T db psql -U fp -d postgres -c "DROP DATABASE IF EXISTS fp WITH (FORCE)"
	docker compose exec -T db psql -U fp -d postgres -c "CREATE DATABASE fp OWNER fp"
	@debut=$$(date +%s); \
	docker compose exec -T db pg_restore -U fp -d fp -j 4 --no-owner /dump/fp.dump; \
	rc=$$?; echo "restauration : $$(( $$(date +%s) - debut )) s (code $$rc)"; exit $$rc
	docker compose exec -T db psql -U fp -d fp -v ON_ERROR_STOP=1 \
		-f /docker-entrypoint-initdb.d/01-extensions.sql

fpctl:            ## compile le point d'entrée unique du projet (bin/fpctl)
	go build -o bin/fpctl ./cmd/fpctl

# Régénère les pages de manuel de fpctl depuis leurs sources Markdown
# (cmd/fpctl/man/*.md). Nécessite pandoc — un outil de développement, jamais
# une dépendance d'exécution : les .1 générés sont gravés dans le binaire
# (go:embed) et lus au vol par `man`, présent sur toute machine Unix.
man:              ## régénère les pages de manuel de fpctl (nécessite pandoc)
	@for f in cmd/fpctl/man/*.md; do \
		pandoc -s -t man "$$f" -o "$${f%.md}.1"; \
	done

migrate: db-up fpctl    ## applique les migrations
	./bin/fpctl ingest migrate

ingest: db-up fpctl     ## télécharge, archive et charge les jeux de données
	./bin/fpctl ingest default

# db-up, pas seulement fpctl : sans lui, un conteneur arrêté (reboot,
# `docker stop` par quelqu'un d'autre sur cette machine partagée) fait
# échouer la construction sur une erreur de connexion plutôt que de
# redémarrer la base — constaté en pratique (make install en échec), alors
# que migrate/ingest/test s'en protégeaient déjà.
build: db-up fpctl      ## génère le site statique dans ./site
	./bin/fpctl build site

# --- Secondary pages (ballots, municipalities, companies, shareholders) -------
# Three steps; see docs/publication-dynamique-conception.md, section 10.
#
#   1. export-json         the output nodes of the build (export-ballots, ...) read
#                          the SQL views export.* and write one JSON per entity
#                          straight into the fp-data bucket (S3); a node is
#                          skipped when its tables and code have not changed
#   2. fpserve serve       renders the pages on the fly from the bucket
#                          (-secondary=auto: a static file wins when it exists)
#   3. build-secondary     or writes them as static files from the same JSON
#
# The municipality dressing (neighbouring addresses, map, sponsorships) and
# layout.json come from the site build, which writes them to the same bucket:
# fpctl build site -export-bucket fp-data -skip-secondary-pages.
# The export prerequisites (ingestion, materialized views) are declared in the
# dependency tree: see fpctl list deps --pages, group "export".
export-json: db-up fpctl  ## step 1: write one JSON per entity into the fp-data bucket
	./bin/fpctl build export -export-bucket fp-data

build-secondary:          ## step 3, static option: write the secondary pages into ./site from ./export
	go run ./cmd/fpserve build -json export -out site

# --- Staging under /fp ----------------------------------------------------------
# The site built with the /fp prefix, its main pages in the bucket
# fp-site-staging and its JSON objects in $(STAGING_DIR)/export, served by the
# fpserve-staging container (docker-compose.yml, profile "staging"). The "docs" reverse proxy of
# the development machine forwards /fp/ to 127.0.0.1:8147.
# DATABASE_URL must point at the development database (the host cluster, port 5433).
STAGING_DIR ?= $(HOME)/dev/temp/fp-staging
STAGING_ENV  = FP_S3_ENDPOINT=localhost:9092 FP_STAGING_SITE=$(STAGING_DIR)/site FP_STAGING_EXPORT=$(STAGING_DIR)/export
staging: fpctl     ## build with root /fp, export the JSON, upload the pages, (re)start fpserve-staging
	mkdir -p $(STAGING_DIR)/export
	$(STAGING_ENV) ./bin/fpctl build site -root /fp -skip-secondary-pages -export-dir $(STAGING_DIR)/export -out $(STAGING_DIR)/site
	$(STAGING_ENV) ./bin/fpctl sync site -force -dir $(STAGING_DIR)/site -bucket fp-site-staging
	$(STAGING_ENV) docker compose --profile staging up -d --build --force-recreate fpserve-staging

# --- Production -----------------------------------------------------------------
# The server of faits-politiques.fr (docs/production-fpserve.md). To run after
# every publication of the static pages: it reads layout.json, hence the name of
# the stylesheet, at start-up.
PROD_DIR ?= $(HOME)/prod/faits-politiques
production-server:        ## (re)start the production fpserve container
	FP_PROD_EXPORT=$(PROD_DIR)/export docker compose --profile production up -d --build --force-recreate fpserve-production

verify: fpctl           ## contrôles de cohérence des données chargées
	./bin/fpctl verify data

site: ingest verify build

# rsync, pas cp -a : ne transfère que ce qui a changé (le site pèse plusieurs
# Go) et --delete retire du répertoire publié les pages qu'un site reconstruit
# n'a plus. Ne dépend QUE de build (pas de site, donc pas d'ingest/verify) :
# publier ce qui vient d'être construit est une étape distincte de reconstruire
# les données, à enchaîner soi-même (make site && make install) quand les deux
# sont voulues.
install: build          ## publie ./site vers $(DEPLOY_DIR) — déploiement réel (voir Caddyfile)
	@test -d site || { echo "site/ absent — lancer d'abord make build" >&2; exit 1; }
	rsync -a --delete site/ $(DEPLOY_DIR)/
	@echo "publié dans $(DEPLOY_DIR)"

test: db-up       ## rejoue les garanties structurelles sur la base chargée
	@for f in db/tests/*.sql; do \
		echo "--- $$f"; \
		docker compose exec -T db psql -v ON_ERROR_STOP=1 -U fp -d fp -f - < $$f | grep -E 'NOTICE|ERROR' || true; \
	done

lint-delete-copy: ## interdit le motif DELETE (table entière) + COPY direct dans un connecteur
	./scripts/check-delete-copy.sh

reset: db-down    ## repart de zéro (détruit la base, garde l'archive brute)
	docker volume rm -f faits-politiquesfr_fp_pgdata 2>/dev/null || true
