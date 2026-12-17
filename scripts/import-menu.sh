#!/usr/bin/env bash
set -euo pipefail

# Import/update menu data into the running backend container (idempotent, never uses --reset).
#
# Usage:
#   ./scripts/import-menu.sh
#   ENV_FILE=.env.prod MENU_FILE="/data/menu.xlsx" ./scripts/import-menu.sh

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${ENV_FILE:-.env}"
MENU_FILE="${MENU_FILE:-/data/menu.xlsx}"
IMAGE_MAP="${IMAGE_MAP:-/data/image_map.json}"
STRICT="${STRICT:-true}"

cd "${ROOT_DIR}"

if [[ ! -f "${ENV_FILE}" ]]; then
  echo "ERROR: ${ENV_FILE} not found." >&2
  exit 1
fi

echo "==> [import-menu] Checking menu files inside backend container..."
docker compose --env-file "${ENV_FILE}" exec -T backend test -f "${MENU_FILE}" || {
  echo "ERROR: Menu file not found in container: ${MENU_FILE}" >&2
  echo "Copy it into ${ROOT_DIR}/data/ first." >&2
  exit 1
}

ARGS=(--file "${MENU_FILE}")
if [[ "${STRICT}" != "false" ]]; then
  ARGS+=(--strict)
fi
if docker compose --env-file "${ENV_FILE}" exec -T backend test -f "${IMAGE_MAP}"; then
  ARGS+=(--image-map "${IMAGE_MAP}")
else
  echo "WARN: Image map not found at ${IMAGE_MAP}, continuing without --image-map."
fi

echo "==> [import-menu] Running idempotent menu import..."
docker compose --env-file "${ENV_FILE}" exec -T backend /app/importmenu "${ARGS[@]}"
echo "==> [import-menu] Menu import complete."
