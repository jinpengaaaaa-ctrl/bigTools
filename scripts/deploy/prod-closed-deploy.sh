#!/usr/bin/env bash
set -Eeuo pipefail
IFS=$'\n\t'

SCRIPT_NAME="$(basename "$0")"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="${REPO_ROOT:-$(cd "$SCRIPT_DIR/../.." && pwd)}"

PROD_DIR="${PROD_DIR:-/opt/bigtools}"
BACKUP_ROOT="${BACKUP_ROOT:-/opt/backups}"
API_HEALTH_URL="${API_HEALTH_URL:-https://api.example.com/health}"
SHOP_URL="${SHOP_URL:-https://shop.example.com/}"
ADMIN_URL="${ADMIN_URL:-https://admin.example.com/}"
SUPPLIER_URL="${SUPPLIER_URL:-https://supplier.example.com/}"
SOURCE_DIR="${SOURCE_DIR:-$REPO_ROOT}"
DOCKER_BIN="${DOCKER_BIN:-docker}"
COMPOSE_ARGS="${COMPOSE_ARGS:-compose}"
GO_IMAGE="${GO_IMAGE:-golang:1.26.3-alpine}"

if [[ "$(id -u)" -eq 0 ]]; then
  SUDO=()
else
  SUDO=(sudo)
fi

MODE=""
BACKUP_DIR=""
IMAGE_TAG="${IMAGE_TAG:-}"
RESTORE_DB="${RESTORE_DB:-no}"
RESTORE_CADDY="${RESTORE_CADDY:-no}"

log() {
  printf '[%s] %s\n' "$(date +%H:%M:%S)" "$*"
}

fail() {
  printf 'ERROR: %s\n' "$*" >&2
  exit 1
}

usage() {
  cat <<USAGE
Usage:
  bash $SCRIPT_NAME --plan
  bash $SCRIPT_NAME --precheck
  bash $SCRIPT_NAME --backup-only
  bash $SCRIPT_NAME --db-dry-run
  bash $SCRIPT_NAME --build-only
  CONFIRM_PROD_CLOSED_DEPLOY=yes CONFIRM_FEATURE_FLAGS_OFF=yes bash $SCRIPT_NAME --deploy
  CONFIRM_PROD_ROLLBACK=yes bash $SCRIPT_NAME --rollback --backup-dir /opt/backups/xxx

Safe defaults:
  --deploy refuses to run unless CONFIRM_PROD_CLOSED_DEPLOY=yes and CONFIRM_FEATURE_FLAGS_OFF=yes.
  --rollback refuses to run unless CONFIRM_PROD_ROLLBACK=yes.
  --rollback does not restore the database unless CONFIRM_DB_RESTORE=yes is also set.
  --rollback does not restart Caddy unless RESTORE_CADDY=yes is also set.

Environment:
  PROD_DIR        default: /opt/bigtools
  BACKUP_ROOT     default: /opt/backups
  SOURCE_DIR      default: repository root containing this script
  IMAGE_TAG       default for build-only: bigtools-prod:closed-<commit>
USAGE
}

parse_args() {
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --plan|--precheck|--backup-only|--db-dry-run|--build-only|--deploy|--rollback)
        [[ -z "$MODE" ]] || fail "only one mode can be selected"
        MODE="$1"
        shift
        ;;
      --backup-dir)
        [[ $# -ge 2 ]] || fail "--backup-dir requires a value"
        BACKUP_DIR="$2"
        shift 2
        ;;
      --restore-db)
        RESTORE_DB="yes"
        shift
        ;;
      --restore-caddy)
        RESTORE_CADDY="yes"
        shift
        ;;
      -h|--help)
        usage
        exit 0
        ;;
      *)
        fail "unknown argument: $1"
        ;;
    esac
  done
  [[ -n "$MODE" ]] || fail "missing mode; use --plan for a safe preview"
}

docker_compose() {
  local -a compose_args
  IFS=' ' read -r -a compose_args <<< "$COMPOSE_ARGS"
  "${SUDO[@]}" "$DOCKER_BIN" "${compose_args[@]}" "$@"
}

command_exists() {
  command -v "$1" >/dev/null 2>&1
}

require_prod_dir() {
  "${SUDO[@]}" test -d "$PROD_DIR" || fail "production directory not found: $PROD_DIR"
}

prod_file_exists() {
  local path="$1"
  "${SUDO[@]}" test -f "$PROD_DIR/$path"
}

require_prod_file() {
  local path="$1"
  prod_file_exists "$path" || fail "required production file missing: $path"
}

safe_sha256() {
  local file="$1"
  if command_exists sha256sum; then
    if [[ -r "$file" ]]; then
      sha256sum "$file" | awk '{print $1}'
    else
      "${SUDO[@]}" sha256sum "$file" | awk '{print $1}'
    fi
  elif command_exists shasum; then
    if [[ -r "$file" ]]; then
      shasum -a 256 "$file" | awk '{print $1}'
    else
      "${SUDO[@]}" shasum -a 256 "$file" | awk '{print $1}'
    fi
  else
    printf 'unavailable'
  fi
}

file_size() {
  local file="$1"
  if stat -c %s "$file" >/dev/null 2>&1; then
    stat -c %s "$file"
  else
    stat -f %z "$file"
  fi
}

copy_if_exists() {
  local src="$1"
  local dst="$2"
  if "${SUDO[@]}" test -e "$src"; then
    "${SUDO[@]}" cp -a "$src" "$dst"
  fi
}

sqlite_backup() {
  local src="$1"
  local dst="$2"
  if command_exists sqlite3; then
    "${SUDO[@]}" sqlite3 "$src" ".backup '$dst'"
  elif command_exists python3; then
    "${SUDO[@]}" python3 - "$src" "$dst" <<'PY'
import sqlite3
import sys

src, dst = sys.argv[1], sys.argv[2]
with sqlite3.connect(src) as source:
    with sqlite3.connect(dst) as target:
        source.backup(target)
PY
  else
    fail "sqlite3 and python3 are unavailable; refusing unsafe live SQLite copy"
  fi
}

sqlite_integrity_check() {
  local db="$1"
  if command_exists sqlite3; then
    if [[ -r "$db" ]]; then
      sqlite3 "$db" "PRAGMA integrity_check;"
    else
      "${SUDO[@]}" sqlite3 "$db" "PRAGMA integrity_check;"
    fi
  elif command_exists python3; then
    local -a python_cmd
    if [[ -r "$db" ]]; then
      python_cmd=(python3)
    else
      python_cmd=("${SUDO[@]}" python3)
    fi
    "${python_cmd[@]}" - "$db" <<'PY'
import sqlite3
import sys

db = sys.argv[1]
with sqlite3.connect(db) as conn:
    print(conn.execute("PRAGMA integrity_check;").fetchone()[0])
PY
  else
    fail "sqlite3 and python3 are unavailable; cannot integrity-check SQLite backup"
  fi
}

feature_flags_closed() {
  require_prod_file "runtime/config.yml"
  "${SUDO[@]}" python3 - "$PROD_DIR/runtime/config.yml" <<'PY'
from pathlib import Path
import sys

path = Path(sys.argv[1])
text = path.read_text(encoding="utf-8", errors="ignore")
flags = {
    "supplier_portal_enabled": None,
    "supplier_registration_enabled": None,
    "after_sale_enabled": None,
}
in_features = False
for raw in text.splitlines():
    line = raw.rstrip("\n")
    stripped = line.strip()
    if not stripped or stripped.startswith("#"):
        continue
    indent = len(line) - len(line.lstrip(" "))
    if indent == 0:
        in_features = stripped == "features:"
        continue
    if in_features and indent > 0 and ":" in stripped:
        key, value = stripped.split(":", 1)
        key = key.strip()
        if key in flags:
            flags[key] = value.strip().strip("'\"").lower()
closed = all(flags[k] in (None, "", "null", "false", "0", "no", "off") for k in ("supplier_registration_enabled", "after_sale_enabled"))
for key, value in flags.items():
    print(f"{key}=" + ("false(default)" if value in (None, "", "null") else value))
print("supplier_registration_after_sale_flags_closed=" + str(closed).lower())
sys.exit(0 if closed else 2)
PY
}

compose_app_image() {
  require_prod_file "compose.yaml"

  local image
  image="$(
    (
      cd "$PROD_DIR"
      docker_compose config --format json 2>/dev/null |
        python3 -c 'import json,sys; data=json.load(sys.stdin); print(data.get("services", {}).get("app", {}).get("image", ""))' 2>/dev/null
    ) || true
  )"
  if [[ -n "$image" ]]; then
    printf '%s\n' "$image"
    return 0
  fi

  "${SUDO[@]}" python3 - "$PROD_DIR/compose.yaml" <<'PY'
from pathlib import Path
import sys

path = Path(sys.argv[1])
in_services = False
in_app = False
app_indent = None
for raw in path.read_text(encoding="utf-8", errors="ignore").splitlines():
    line = raw.split("#", 1)[0].rstrip()
    if not line.strip():
        continue
    indent = len(line) - len(line.lstrip(" "))
    stripped = line.strip()
    if indent == 0:
        in_services = stripped == "services:"
        in_app = False
        app_indent = None
        continue
    if in_services and indent == 2 and stripped == "app:":
        in_app = True
        app_indent = indent
        continue
    if in_app and indent <= app_indent:
        in_app = False
    if in_app and stripped.startswith("image:"):
        print(stripped.split(":", 1)[1].strip().strip("'\""))
        sys.exit(0)
sys.exit(1)
PY
}

running_app_image() {
  local cid image
  cid="$(
    (
      cd "$PROD_DIR"
      docker_compose ps -q app 2>/dev/null
    ) || true
  )"
  if [[ -n "$cid" ]]; then
    image="$("${SUDO[@]}" "$DOCKER_BIN" inspect "$cid" --format '{{.Config.Image}}' 2>/dev/null || true)"
  else
    image="$("${SUDO[@]}" "$DOCKER_BIN" inspect dujiao-next-app-1 --format '{{.Config.Image}}' 2>/dev/null || true)"
  fi
  printf '%s\n' "$image"
}

check_compose_app_image_consistency() {
  local expected="${1:-}"
  local compose_image running_image
  compose_image="$(compose_app_image || true)"
  [[ -n "$compose_image" ]] || fail "compose app image not found; fix $PROD_DIR/compose.yaml before restarting app"
  running_image="$(running_app_image)"

  printf 'compose_app_image=%s\n' "$compose_image"
  if [[ -n "$running_image" ]]; then
    printf 'running_app_image=%s\n' "$running_image"
  else
    printf 'running_app_image=missing\n'
  fi

  if [[ -n "$running_image" && "$compose_image" != "$running_image" ]]; then
    fail "compose app image does not match running app image; fix compose.yaml before restarting app"
  fi
  if [[ -n "$expected" && "$compose_image" != "$expected" ]]; then
    fail "compose app image does not match expected image $expected; update compose.yaml before app-only deploy/restart"
  fi
}

current_commit() {
  git -C "$SOURCE_DIR" rev-parse --short HEAD 2>/dev/null || printf 'unknown'
}

default_image_tag() {
  local commit
  commit="$(current_commit)"
  printf 'bigtools-prod:closed-%s' "$commit"
}

print_plan() {
  cat <<PLAN
Production closed-feature deployment script.

Modes:
  --plan         Print this plan only. No production connection or mutation.
  --precheck     Read-only production checks: paths, Docker, health, containers, feature flags.
  --backup-only  Create a non-disruptive backup. Does not stop or restart app/redis/Caddy.
  --db-dry-run   Copy production DB and run AutoMigrate against the copy only.
  --build-only   Build a new app image with an explicit tag. Does not switch containers.
  --deploy       Requires double confirmation env vars; switches only app image.
  --rollback     Requires rollback confirmation; restores from an explicit backup dir.

Defaults:
  PROD_DIR=$PROD_DIR
  BACKUP_ROOT=$BACKUP_ROOT
  SOURCE_DIR=$SOURCE_DIR
  API_HEALTH_URL=$API_HEALTH_URL
  SHOP_URL=$SHOP_URL
  ADMIN_URL=$ADMIN_URL
  SUPPLIER_URL=$SUPPLIER_URL

No mode prints .env, config.yml, secrets, payment keys, tokens, full card secrets, or database rows.
PLAN
}

run_precheck() {
  require_prod_dir
  log "production directory: exists"

  for file in compose.yaml runtime/config.yml runtime/Caddyfile runtime/api/db/dujiao.db; do
    if prod_file_exists "$file"; then
      printf 'file_ok=%s\n' "$file"
    else
      printf 'file_missing=%s\n' "$file"
    fi
  done

  command_exists "$DOCKER_BIN" && echo "docker=available" || echo "docker=missing"
  if "${SUDO[@]}" "$DOCKER_BIN" compose version >/dev/null 2>&1; then
    echo "docker_compose=available"
  else
    echo "docker_compose=missing"
  fi

  local code
  code="$(curl -k -sS -m 20 -o /dev/null -w "%{http_code}" "$API_HEALTH_URL" || true)"
  printf 'api_health_http=%s\n' "$code"

  (
    cd "$PROD_DIR"
    docker_compose ps
  )

  check_compose_app_image_consistency
  feature_flags_closed
}

create_backup() {
  require_prod_dir
  require_prod_file ".env"
  require_prod_file "compose.yaml"
  require_prod_file "runtime/config.yml"
  require_prod_file "runtime/Caddyfile"
  require_prod_file "runtime/api/db/dujiao.db"

  local ts backup_dir tmp_db health_code
  ts="$(date +%Y%m%d-%H%M%S)"
  backup_dir="$BACKUP_ROOT/bigtools-before-prod-closed-deploy-$ts"

  "${SUDO[@]}" mkdir -p "$backup_dir"
  "${SUDO[@]}" chmod 700 "$backup_dir"
  if [[ "$(id -u)" -ne 0 ]]; then
    "${SUDO[@]}" chown "$(id -u):$(id -g)" "$backup_dir"
  fi

  copy_if_exists "$PROD_DIR/.env" "$backup_dir/env"
  copy_if_exists "$PROD_DIR/compose.yaml" "$backup_dir/compose.yaml"
  copy_if_exists "$PROD_DIR/runtime/config.yml" "$backup_dir/config.yml"
  copy_if_exists "$PROD_DIR/runtime/Caddyfile" "$backup_dir/Caddyfile"
  copy_if_exists "$PROD_DIR/runtime/bootstrap-credentials.txt" "$backup_dir/bootstrap-credentials.txt"

  tmp_db="$backup_dir/dujiao.db.tmp"
  sqlite_backup "$PROD_DIR/runtime/api/db/dujiao.db" "$tmp_db"
  sqlite_integrity_check "$tmp_db" > "$backup_dir/db-integrity.txt"
  "${SUDO[@]}" mv "$tmp_db" "$backup_dir/dujiao.db"
  "${SUDO[@]}" rm -f "$tmp_db-shm" "$tmp_db-wal"

  (
    cd "$PROD_DIR"
    docker_compose ps > "$backup_dir/docker-compose-ps.txt"
    docker_compose images > "$backup_dir/docker-compose-images.txt"
    "${SUDO[@]}" "$DOCKER_BIN" inspect dujiao-next-app-1 \
      --format '{{.Image}} {{.Config.Image}}' \
      > "$backup_dir/app-image.txt" 2>/dev/null || true
  )

  health_code="$(curl -k -sS -m 20 -o "$backup_dir/prod-health-body.txt" -w "%{http_code}" "$API_HEALTH_URL" || true)"
  printf 'api_health_http=%s\n' "$health_code" > "$backup_dir/prod-health-summary.txt"

  echo "backup_dir=$backup_dir"
  echo "backup_files:"
  find "$backup_dir" -maxdepth 1 -type f | sort | while read -r file; do
    printf '%s\t%s bytes\tsha256=%s\n' "$(basename "$file")" "$(file_size "$file")" "$(safe_sha256 "$file")"
  done
}

schema_snapshot() {
  local db="$1"
  local out="$2"
  if command_exists sqlite3; then
    if [[ -r "$db" ]]; then
      sqlite3 "$db" "SELECT type || ':' || name FROM sqlite_schema WHERE name NOT LIKE 'sqlite_%' ORDER BY type, name;" > "$out"
    else
      "${SUDO[@]}" sqlite3 "$db" "SELECT type || ':' || name FROM sqlite_schema WHERE name NOT LIKE 'sqlite_%' ORDER BY type, name;" > "$out"
    fi
  else
    local -a python_cmd
    if [[ -r "$db" ]]; then
      python_cmd=(python3)
    else
      python_cmd=("${SUDO[@]}" python3)
    fi
    "${python_cmd[@]}" - "$db" "$out" <<'PY'
import sqlite3
import sys

db, out = sys.argv[1], sys.argv[2]
with sqlite3.connect(db) as conn, open(out, "w", encoding="utf-8") as fh:
    for row in conn.execute("SELECT type || ':' || name FROM sqlite_schema WHERE name NOT LIKE 'sqlite_%' ORDER BY type, name"):
        fh.write(row[0] + "\n")
PY
  fi
}

run_db_dry_run() {
  require_prod_dir
  require_prod_file "runtime/api/db/dujiao.db"
  [[ -d "$SOURCE_DIR/src/api" ]] || fail "SOURCE_DIR must contain src/api for db dry-run: $SOURCE_DIR"
  command_exists "$DOCKER_BIN" || fail "docker is required for db dry-run"

  local ts dry_dir dry_db before after
  ts="$(date +%Y%m%d-%H%M%S)"
  dry_dir="/tmp/bigtools-prod-db-dryrun-$ts"
  dry_db="$dry_dir/dujiao.dryrun.db"
  before="$dry_dir/schema-before.txt"
  after="$dry_dir/schema-after.txt"

  mkdir -p "$dry_dir"
  chmod 700 "$dry_dir"

  sqlite_backup "$PROD_DIR/runtime/api/db/dujiao.db" "$dry_db"
  sqlite_integrity_check "$dry_db" > "$dry_dir/integrity-before.txt"
  schema_snapshot "$dry_db" "$before"
  LC_ALL=C sort "$before" -o "$before"

  "${SUDO[@]}" "$DOCKER_BIN" run --rm \
    -v "$SOURCE_DIR/src/api":/src/api:ro \
    -v "$dry_dir":/dry \
    "$GO_IMAGE" sh -lc '
set -euo pipefail
work="$(mktemp -d)"
cp -a /src/api "$work/api"
cd "$work/api"
mkdir -p cmd/phase4f-migrate-check
cat > cmd/phase4f-migrate-check/main.go <<'"'"'GO'"'"'
package main

import (
	"fmt"
	"os"

	"github.com/dujiao-next/internal/models"
)

func main() {
	if err := models.InitDB("sqlite", "/dry/dujiao.dryrun.db", models.DBPoolConfig{
		MaxOpenConns: 1,
		MaxIdleConns: 1,
		Mode:         "release",
	}); err != nil {
		fmt.Fprintf(os.Stderr, "init db: %v\n", err)
		os.Exit(1)
	}
	if err := models.AutoMigrate(); err != nil {
		fmt.Fprintf(os.Stderr, "auto migrate: %v\n", err)
		os.Exit(1)
	}
	sqlDB, err := models.DB.DB()
	if err == nil {
		_ = sqlDB.Close()
	}
}
GO
/usr/local/go/bin/go run ./cmd/phase4f-migrate-check
'

  if [[ "$(id -u)" -ne 0 ]]; then
    "${SUDO[@]}" chown -R "$(id -u):$(id -g)" "$dry_dir"
  fi

  sqlite_integrity_check "$dry_db" > "$dry_dir/integrity-after.txt"
  schema_snapshot "$dry_db" "$after"
  LC_ALL=C sort "$after" -o "$after"

  echo "dry_run_dir=$dry_dir"
  echo "dry_run_db=$(basename "$dry_db")"
  echo "integrity_before=$(cat "$dry_dir/integrity-before.txt")"
  echo "integrity_after=$(cat "$dry_dir/integrity-after.txt")"
  echo "schema_before_count=$(wc -l < "$before" | tr -d ' ')"
  echo "schema_after_count=$(wc -l < "$after" | tr -d ' ')"
  echo "schema_added:"
  LC_ALL=C comm -13 "$before" "$after" || true

  echo "core_table_readability:"
  for table in admins users products orders order_items card_secrets; do
    if sqlite_table_readable "$dry_db" "$table"; then
      printf '%s=yes\n' "$table"
    else
      printf '%s=no\n' "$table"
    fi
  done

  echo "new_supplier_after_sale_objects:"
  for table in suppliers supplier_product_permissions supplier_daily_resets after_sale_tickets after_sale_messages after_sale_status_histories stock_events; do
    if sqlite_table_exists "$dry_db" "$table"; then
      printf '%s=yes\n' "$table"
    else
      printf '%s=no\n' "$table"
    fi
  done

  echo "extended_card_secret_columns:"
  for column in supplier_id source_type card_hash problem_status after_sale_status replaced_by_card_id replacement_for_card_id added_by_type added_by_id deleted_by_type deleted_by_id deleted_at; do
    if sqlite_column_exists "$dry_db" "card_secrets" "$column"; then
      printf '%s=yes\n' "$column"
    else
      printf '%s=no\n' "$column"
    fi
  done
}

sqlite_table_exists() {
  local db="$1"
  local table="$2"
  if command_exists sqlite3; then
    local count
    if [[ -r "$db" ]]; then
      count="$(sqlite3 "$db" "SELECT COUNT(1) FROM sqlite_schema WHERE type='table' AND name='$table';")"
    else
      count="$("${SUDO[@]}" sqlite3 "$db" "SELECT COUNT(1) FROM sqlite_schema WHERE type='table' AND name='$table';")"
    fi
    [[ "$count" == "1" ]]
  else
    local -a python_cmd
    if [[ -r "$db" ]]; then
      python_cmd=(python3)
    else
      python_cmd=("${SUDO[@]}" python3)
    fi
    "${python_cmd[@]}" - "$db" "$table" <<'PY'
import sqlite3
import sys

db, table = sys.argv[1], sys.argv[2]
with sqlite3.connect(db) as conn:
    count = conn.execute("SELECT COUNT(1) FROM sqlite_schema WHERE type='table' AND name=?", (table,)).fetchone()[0]
sys.exit(0 if count == 1 else 1)
PY
  fi
}

sqlite_table_readable() {
  local db="$1"
  local table="$2"
  if command_exists sqlite3; then
    if [[ -r "$db" ]]; then
      sqlite3 "$db" "SELECT 1 FROM \"$table\" LIMIT 1;" >/dev/null 2>&1 || sqlite3 "$db" "SELECT COUNT(1) FROM \"$table\";" >/dev/null 2>&1
    else
      "${SUDO[@]}" sqlite3 "$db" "SELECT 1 FROM \"$table\" LIMIT 1;" >/dev/null 2>&1 || "${SUDO[@]}" sqlite3 "$db" "SELECT COUNT(1) FROM \"$table\";" >/dev/null 2>&1
    fi
  else
    local -a python_cmd
    if [[ -r "$db" ]]; then
      python_cmd=(python3)
    else
      python_cmd=("${SUDO[@]}" python3)
    fi
    "${python_cmd[@]}" - "$db" "$table" <<'PY'
import sqlite3
import sys

db, table = sys.argv[1], sys.argv[2]
try:
    with sqlite3.connect(db) as conn:
        conn.execute(f'SELECT COUNT(1) FROM "{table}"').fetchone()
except Exception:
    sys.exit(1)
PY
  fi
}

sqlite_column_exists() {
  local db="$1"
  local table="$2"
  local column="$3"
  if command_exists sqlite3; then
    local count
    if [[ -r "$db" ]]; then
      count="$(sqlite3 "$db" "SELECT COUNT(1) FROM pragma_table_info('$table') WHERE name='$column';")"
    else
      count="$("${SUDO[@]}" sqlite3 "$db" "SELECT COUNT(1) FROM pragma_table_info('$table') WHERE name='$column';")"
    fi
    [[ "$count" == "1" ]]
  else
    local -a python_cmd
    if [[ -r "$db" ]]; then
      python_cmd=(python3)
    else
      python_cmd=("${SUDO[@]}" python3)
    fi
    "${python_cmd[@]}" - "$db" "$table" "$column" <<'PY'
import sqlite3
import sys

db, table, column = sys.argv[1], sys.argv[2], sys.argv[3]
with sqlite3.connect(db) as conn:
    rows = conn.execute(f'PRAGMA table_info("{table}")').fetchall()
sys.exit(0 if any(row[1] == column for row in rows) else 1)
PY
  fi
}

run_build_only() {
  [[ -d "$SOURCE_DIR" ]] || fail "source directory not found: $SOURCE_DIR"
  [[ -f "$SOURCE_DIR/deploy/Dockerfile.source" ]] || fail "Dockerfile not found: $SOURCE_DIR/deploy/Dockerfile.source"
  command_exists "$DOCKER_BIN" || fail "docker is required for build-only"

  local tag
  tag="${IMAGE_TAG:-$(default_image_tag)}"

  log "building image without switching production containers: $tag"
  "${SUDO[@]}" "$DOCKER_BIN" build -t "$tag" -f "$SOURCE_DIR/deploy/Dockerfile.source" "$SOURCE_DIR"
  "${SUDO[@]}" "$DOCKER_BIN" image inspect "$tag" --format 'image={{.Id}} created={{.Created}}'
}

run_deploy() {
  [[ "${CONFIRM_PROD_CLOSED_DEPLOY:-}" == "yes" ]] || fail "deploy refused: set CONFIRM_PROD_CLOSED_DEPLOY=yes"
  [[ "${CONFIRM_FEATURE_FLAGS_OFF:-}" == "yes" ]] || fail "deploy refused: set CONFIRM_FEATURE_FLAGS_OFF=yes"
  require_prod_dir
  require_prod_file "compose.yaml"
  feature_flags_closed >/dev/null

  local tag backup_dir override
  tag="${IMAGE_TAG:-$(default_image_tag)}"
  check_compose_app_image_consistency "$tag"

  log "creating backup before app-only closed-feature deploy"
  backup_dir="$(create_backup | awk -F= '/^backup_dir=/{print $2}' | tail -1)"
  [[ -n "$backup_dir" ]] || fail "backup did not return a backup_dir"

  override="$(mktemp /tmp/bigtools-prod-app-image.XXXXXX.yaml)"
  cat > "$override" <<YAML
services:
  app:
    image: ${tag}
YAML

  (
    cd "$PROD_DIR"
    docker_compose -f compose.yaml -f "$override" up -d --no-deps app
  )

  local code
  code="$(curl -k -sS -m 30 -o /dev/null -w "%{http_code}" "$API_HEALTH_URL" || true)"
  echo "api_health_http=$code"
  if [[ "$code" != "200" ]]; then
    echo "deploy health check failed"
    echo "rollback_hint=CONFIRM_PROD_ROLLBACK=yes bash $SCRIPT_NAME --rollback --backup-dir $backup_dir"
    exit 2
  fi
  echo "backup_dir=$backup_dir"
}

run_rollback() {
  [[ "${CONFIRM_PROD_ROLLBACK:-}" == "yes" ]] || fail "rollback refused: set CONFIRM_PROD_ROLLBACK=yes"
  [[ -n "$BACKUP_DIR" ]] || fail "--rollback requires --backup-dir"
  [[ -d "$BACKUP_DIR" ]] || fail "backup directory not found: $BACKUP_DIR"
  require_prod_dir

  [[ -f "$BACKUP_DIR/compose.yaml" ]] && "${SUDO[@]}" cp -a "$BACKUP_DIR/compose.yaml" "$PROD_DIR/compose.yaml"
  [[ -f "$BACKUP_DIR/config.yml" ]] && "${SUDO[@]}" cp -a "$BACKUP_DIR/config.yml" "$PROD_DIR/runtime/config.yml"

  local previous_image override
  previous_image=""
  if [[ -f "$BACKUP_DIR/app-image.txt" ]]; then
    previous_image="$(awk '{print $2; exit}' "$BACKUP_DIR/app-image.txt")"
  fi
  [[ -n "$previous_image" ]] || previous_image="${ROLLBACK_IMAGE_TAG:-}"
  [[ -n "$previous_image" ]] || fail "previous image not found; set ROLLBACK_IMAGE_TAG"

  override="$(mktemp /tmp/bigtools-prod-app-rollback.XXXXXX.yaml)"
  cat > "$override" <<YAML
services:
  app:
    image: ${previous_image}
YAML

  (
    cd "$PROD_DIR"
    docker_compose -f compose.yaml -f "$override" up -d --no-deps app
  )

  if [[ "$RESTORE_CADDY" == "yes" ]]; then
    [[ -f "$BACKUP_DIR/Caddyfile" ]] || fail "Caddyfile backup missing"
    "${SUDO[@]}" cp -a "$BACKUP_DIR/Caddyfile" "$PROD_DIR/runtime/Caddyfile"
    (
      cd "$PROD_DIR"
      docker_compose exec -T caddy caddy validate --config /etc/caddy/Caddyfile
      docker_compose restart caddy
    )
  fi

  if [[ "$RESTORE_DB" == "yes" ]]; then
    [[ "${CONFIRM_DB_RESTORE:-}" == "yes" ]] || fail "database restore requires CONFIRM_DB_RESTORE=yes"
    [[ -f "$BACKUP_DIR/dujiao.db" ]] || fail "database backup missing"
    local stamp
    stamp="$(date +%Y%m%d-%H%M%S)"
    (
      cd "$PROD_DIR"
      docker_compose stop app
      "${SUDO[@]}" cp -a runtime/api/db/dujiao.db "runtime/api/db/dujiao.db.before-restore-$stamp"
      "${SUDO[@]}" cp -a "$BACKUP_DIR/dujiao.db" runtime/api/db/dujiao.db
      sqlite_integrity_check runtime/api/db/dujiao.db
      docker_compose start app
    )
  fi

  local code
  code="$(curl -k -sS -m 30 -o /dev/null -w "%{http_code}" "$API_HEALTH_URL" || true)"
  echo "api_health_http=$code"
  (
    cd "$PROD_DIR"
    docker_compose ps
    docker_compose logs --since=10m app | grep -Eci 'panic|fatal' | awk '{print "panic_or_fatal_count="$1}'
  )
}

main() {
  parse_args "$@"
  case "$MODE" in
    --plan)
      print_plan
      ;;
    --precheck)
      run_precheck
      ;;
    --backup-only)
      create_backup
      ;;
    --db-dry-run)
      run_db_dry_run
      ;;
    --build-only)
      run_build_only
      ;;
    --deploy)
      run_deploy
      ;;
    --rollback)
      run_rollback
      ;;
    *)
      fail "unsupported mode: $MODE"
      ;;
  esac
}

main "$@"
