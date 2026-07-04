#!/usr/bin/env bash
set -Eeuo pipefail

cd "$(dirname "$0")"

bash backup.sh
docker compose pull --ignore-buildable
docker compose up -d --build --remove-orphans
docker compose ps
