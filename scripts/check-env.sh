#!/usr/bin/env sh
set -eu

ENV_FILE="${1:-.env}"

if [ ! -f "$ENV_FILE" ]; then
  echo "Missing $ENV_FILE. Copy .env.example to .env first."
  exit 1
fi

for key in SHOP_DOMAIN ADMIN_DOMAIN API_DOMAIN SUPPLIER_DOMAIN REDIS_PASSWORD; do
  if ! grep -q "^${key}=" "$ENV_FILE"; then
    echo "Missing required key: $key"
    exit 1
  fi
done

echo "Environment file structure looks OK."
