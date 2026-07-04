#!/usr/bin/env sh
set -eu

API_URL="${API_URL:-https://api.example.com}"

curl -fsS "$API_URL/health"
echo
