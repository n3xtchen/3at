#!/usr/bin/env bash
set -euo pipefail

# Dedicated maintenance script for upgrading cached database/cache Docker images (mysql, redis).
# App image upgrades are handled by scripts/deploy.sh --upgrade-app.
#
# Usage:
#   ./scripts/upgrade-images.sh db
#   ENV_FILE=.env.prod BACKUP_DIR=/opt/3at/backups ./scripts/upgrade-images.sh db
#   ENV_FILE=.env.prod SKIP_BACKUP=true ./scripts/upgrade-images.sh db

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${ENV_FILE:-.env}"
BACKUP_DIR="${BACKUP_DIR:-${ROOT_DIR}/backups}"
SKIP_BACKUP="${SKIP_BACKUP:-false}"
MODE="${1:-}"

case "${MODE}" in
  app)
    exec "${ROOT_DIR}/scripts/deploy.sh" --upgrade-app
    ;;
  db)
    ;;
  *)
    echo "Usage: $0 <db|app>" >&2
    exit 1
    ;;
esac

cd "${ROOT_DIR}"

if [[ ! -f "${ENV_FILE}" ]]; then
  echo "ERROR: ${ENV_FILE} not found. Copy .env.prod.example to ${ENV_FILE} and fill secrets first." >&2
  exit 1
fi

backup_mysql() {
  mkdir -p "${BACKUP_DIR}"
  local ts backup_file
  ts="$(date +%Y%m%d-%H%M%S)"
  backup_file="${BACKUP_DIR}/mysql-${ts}.sql.gz"

  if ! docker compose --env-file "${ENV_FILE}" ps --status running --services | grep -qx "mysql"; then
    echo "ERROR: mysql container is not running; cannot perform pre-upgrade backup." >&2
    echo "Start mysql first or re-run with SKIP_BACKUP=true if this is a fresh initialization." >&2
    exit 1
  fi

  echo "==> [upgrade-db] Backing up MySQL to ${backup_file}..."
  if ! docker compose --env-file "${ENV_FILE}" exec -T mysql \
    sh -c 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysqldump --single-transaction --quick --routines --triggers -uroot "$MYSQL_DATABASE"' \
    | gzip > "${backup_file}"; then
    rm -f "${backup_file}"
    echo "ERROR: MySQL backup failed; aborting upgrade." >&2
    exit 1
  fi

  if [[ ! -s "${backup_file}" ]]; then
    rm -f "${backup_file}"
    echo "ERROR: MySQL backup file is empty; aborting upgrade." >&2
    exit 1
  fi

  chmod 600 "${backup_file}"
  echo "==> [upgrade-db] Backup saved: ${backup_file} ($(du -h "${backup_file}" | cut -f1))"
}

if [[ "${SKIP_BACKUP}" != "true" ]]; then
  backup_mysql
else
  echo "==> [upgrade-db] Skipping MySQL backup (SKIP_BACKUP=true)."
fi

echo "==> [upgrade-db] Pulling latest mysql and redis images..."
docker compose --env-file "${ENV_FILE}" pull mysql redis

echo "==> [upgrade-db] Recreating mysql and redis containers and waiting for healthchecks..."
if ! docker compose --env-file "${ENV_FILE}" up -d --wait mysql redis; then
  echo "ERROR: MySQL or Redis failed to become healthy after upgrade." >&2
  docker compose --env-file "${ENV_FILE}" logs --tail=50 mysql redis || true
  exit 1
fi

echo "==> [upgrade-db] Complete."
