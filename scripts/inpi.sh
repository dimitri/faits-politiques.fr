#!/usr/bin/env bash
# Collecte INPI, à lancer par la personne qui détient le compte. Charge le .env
# du dépôt principal (INPI_USERNAME, INPI_PASSWORD), sans rien en afficher.
set -eu
cd "$(dirname "$0")/.."
env_file="${ENV_FILE:-$(dirname "$(git rev-parse --path-format=absolute --git-common-dir)")/.env}"
set -a
. "$env_file"
set +a
exec python3 -I scripts/inpi_collecte.py "$@"
