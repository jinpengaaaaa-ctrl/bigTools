#!/usr/bin/env bash
set -Eeuo pipefail
umask 077

cd "$(dirname "$0")"
mkdir -p backups

STAMP="$(date +%Y%m%d-%H%M%S)"
ARCHIVE="backups/dujiao-next-${STAMP}.tar.gz"

docker compose stop app
trap 'docker compose start app >/dev/null' EXIT
tar -czf "$ARCHIVE" .env runtime/config.yml runtime/bootstrap-credentials.txt runtime/api
docker compose start app >/dev/null
trap - EXIT

find backups -type f -name 'dujiao-next-*.tar.gz' -mtime +14 -delete
echo "$ARCHIVE"
