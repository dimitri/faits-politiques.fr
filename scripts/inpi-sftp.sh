#!/usr/bin/env bash
# Serveur de fichiers de l'INPI (SFTP ou FTP), à lancer par la personne qui
# détient le compte :
#   scripts/inpi-sftp.sh stock          télécharge le stock et le charge en base
#   scripts/inpi-sftp.sh ls [chemin]
#   scripts/inpi-sftp.sh fetch <chemin>...
# Charge le .env du dépôt principal sans rien en afficher.
set -eu
cd "$(dirname "$0")/.."
env_file="${ENV_FILE:-$(dirname "$(git rev-parse --path-format=absolute --git-common-dir)")/.env}"
set -a
. "$env_file"
set +a
export DATABASE_URL="${DATABASE_URL:-postgres://fp:fp@localhost:5433/fp?sslmode=disable}"
if command -v go >/dev/null; then go build -o bin/fpctl ./cmd/fpctl; fi
exec ./bin/fpctl inpi "$@"
