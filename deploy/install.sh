#!/usr/bin/env bash
set -Eeuo pipefail
umask 077

cd "$(dirname "$0")"

MODE="${1:-ip}"
PUBLIC_IP="${PUBLIC_IP:-203.0.113.10}"

if [[ "$MODE" == "domain" ]]; then
  : "${SHOP_DOMAIN:?SHOP_DOMAIN is required for domain mode}"
  : "${API_DOMAIN:?API_DOMAIN is required for domain mode}"
  : "${ADMIN_DOMAIN:?ADMIN_DOMAIN is required for domain mode}"
  SUPPLIER_DOMAIN="${SUPPLIER_DOMAIN:-supplier.${SHOP_DOMAIN#*.}}"
  ALLOWED_ORIGIN_1="https://${SHOP_DOMAIN}"
  ALLOWED_ORIGIN_2="https://${ADMIN_DOMAIN}"
  ALLOWED_ORIGIN_3="https://${SUPPLIER_DOMAIN}"
  SUPPLIER_ALLOWED_ORIGIN_LINE="    - \"${ALLOWED_ORIGIN_3}\""
else
  ALLOWED_ORIGIN_1="http://${PUBLIC_IP}"
  ALLOWED_ORIGIN_2="http://${PUBLIC_IP}"
  SUPPLIER_DOMAIN=""
  SUPPLIER_ALLOWED_ORIGIN_LINE=""
fi

if [[ "$(id -u)" -ne 0 ]]; then
  echo "Run as root: sudo bash install.sh [ip|domain]" >&2
  exit 1
fi

for command in docker openssl; do
  command -v "$command" >/dev/null || {
    echo "Missing required command: $command" >&2
    exit 1
  }
done

docker compose version >/dev/null

mkdir -p runtime/api/{db,uploads,logs} runtime/redis runtime/caddy/{data,config} backups
chmod 700 runtime backups

set_env_value() {
  local key="$1"
  local value="$2"
  if grep -q "^${key}=" .env; then
    sed -i "s|^${key}=.*|${key}=${value}|" .env
  else
    printf '%s=%s\n' "$key" "$value" >> .env
  fi
}

if [[ ! -f .env ]]; then
  REDIS_PASSWORD="$(openssl rand -hex 32)"
  APP_SECRET="$(openssl rand -hex 32)"
  JWT_SECRET="$(openssl rand -hex 32)"
  USER_JWT_SECRET="$(openssl rand -hex 32)"
  ADMIN_PATH="/console-$(openssl rand -hex 12)"
  ADMIN_USERNAME="admin_$(openssl rand -hex 4)"
  ADMIN_PASSWORD="Bt1_$(openssl rand -hex 20)"

  cat > .env <<EOF
REDIS_PASSWORD=${REDIS_PASSWORD}
ADMIN_PATH=${ADMIN_PATH}
EOF

  cat > runtime/bootstrap-credentials.txt <<EOF
Dujiao-Next initial administrator
Username: ${ADMIN_USERNAME}
Password: ${ADMIN_PASSWORD}
Admin path: ${ADMIN_PATH}
Created: $(date --iso-8601=seconds)
EOF

  cat > runtime/config.yml <<EOF
app:
  secret_key: "${APP_SECRET}"
  totp_issuer: "bigTools"

server:
  host: "0.0.0.0"
  port: 8080
  mode: "release"

log:
  dir: "./logs"
  filename: "app.log"
  max_size_mb: 50
  max_backups: 7
  max_age_days: 30
  compress: true

database:
  driver: "sqlite"
  dsn: "./db/dujiao.db"
  pool:
    max_open_conns: 1
    max_idle_conns: 1
    conn_max_lifetime_seconds: 0
    conn_max_idle_time_seconds: 0

jwt:
  secret: "${JWT_SECRET}"
  expire_hours: 24

user_jwt:
  secret: "${USER_JWT_SECRET}"
  expire_hours: 24
  remember_me_expire_hours: 168

features:
  supplier_portal_enabled: false
  supplier_registration_enabled: false
  after_sale_enabled: false

bootstrap:
  default_admin_username: "${ADMIN_USERNAME}"
  default_admin_password: "${ADMIN_PASSWORD}"

telegram_auth:
  enabled: false
  bot_username: ""
  bot_token: ""
  client_secret: ""
  oidc_redirect_uri: ""
  mini_app_url: ""
  login_expire_seconds: 300
  replay_ttl_seconds: 300

redis:
  enabled: true
  host: "redis"
  port: 6379
  password: "${REDIS_PASSWORD}"
  db: 0
  prefix: "dj"

queue:
  enabled: true
  host: "redis"
  port: 6379
  password: "${REDIS_PASSWORD}"
  db: 1
  concurrency: 4
  queues:
    default: 4
    critical: 2
  upstream_sync_interval: "5m"

upload:
  max_size: 10485760
  allowed_types:
    - "image/jpeg"
    - "image/png"
    - "image/gif"
    - "image/webp"
    - "image/svg+xml"
  allowed_extensions:
    - ".jpg"
    - ".jpeg"
    - ".png"
    - ".gif"
    - ".webp"
    - ".svg"
  max_width: 4096
  max_height: 4096

cors:
  allowed_origins:
    - "${ALLOWED_ORIGIN_1}"
    - "${ALLOWED_ORIGIN_2}"
${SUPPLIER_ALLOWED_ORIGIN_LINE}
  allowed_methods:
    - "GET"
    - "POST"
    - "PUT"
    - "PATCH"
    - "DELETE"
    - "OPTIONS"
  allowed_headers:
    - "Content-Type"
    - "Content-Length"
    - "Accept-Encoding"
    - "Authorization"
    - "Cache-Control"
    - "X-Requested-With"
    - "X-CSRF-Token"
    - "X-Lang"
  allow_credentials: true
  max_age: 600

security:
  login_rate_limit:
    window_seconds: 300
    max_attempts: 5
    block_seconds: 900
  password_policy:
    min_length: 12
    require_upper: true
    require_lower: true
    require_number: true
    require_special: false

email:
  enabled: false
  host: ""
  port: 465
  username: ""
  password: ""
  from: ""
  from_name: ""
  use_tls: false
  use_ssl: true
  verify_code:
    expire_minutes: 10
    send_interval_seconds: 60
    max_attempts: 5
    length: 6

order:
  payment_expire_minutes: 15
  max_refund_days: 30

web:
  admin_path: "${ADMIN_PATH}"
EOF
fi

case "$MODE" in
  ip)
    cp Caddyfile.ip runtime/Caddyfile
    ;;
  domain)
    cp Caddyfile.domain runtime/Caddyfile
    set_env_value SHOP_DOMAIN "$SHOP_DOMAIN"
    set_env_value API_DOMAIN "$API_DOMAIN"
    set_env_value ADMIN_DOMAIN "$ADMIN_DOMAIN"
    set_env_value SUPPLIER_DOMAIN "$SUPPLIER_DOMAIN"
    ;;
  *)
    echo "Usage: sudo bash install.sh [ip|domain]" >&2
    exit 1
    ;;
esac

docker compose pull --ignore-buildable
docker compose up -d --build --remove-orphans

echo "Waiting for API health check..."
for _ in {1..30}; do
  if docker compose exec -T app wget -qO- http://127.0.0.1:8080/health >/dev/null 2>&1; then
    if command -v systemctl >/dev/null; then
      install -m 0644 dujiao-next-backup.service /etc/systemd/system/dujiao-next-backup.service
      install -m 0644 dujiao-next-backup.timer /etc/systemd/system/dujiao-next-backup.timer
      systemctl daemon-reload
      systemctl enable --now dujiao-next-backup.timer
    fi
    docker compose ps
    echo
    echo "Initial credentials: $(pwd)/runtime/bootstrap-credentials.txt"
    if [[ "$MODE" == "ip" ]]; then
      echo "Shop:  http://${PUBLIC_IP}/"
      echo "API:   http://${PUBLIC_IP}/health"
      echo "Admin: http://${PUBLIC_IP}$(grep '^ADMIN_PATH=' .env | cut -d= -f2-)"
    else
      echo "Shop:  https://${SHOP_DOMAIN}/"
      echo "API:   https://${API_DOMAIN}/health"
      echo "Admin: https://${ADMIN_DOMAIN}/"
      echo "Supplier: https://${SUPPLIER_DOMAIN}/ (reserved, disabled)"
    fi
    exit 0
  fi
  sleep 4
done

docker compose ps
docker compose logs --tail=100 app
echo "API did not become healthy in time." >&2
exit 1
