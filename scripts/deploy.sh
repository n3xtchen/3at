#!/usr/bin/env bash
set -euo pipefail

# Build tagged Docker images, start/restart services, reload env, upgrade app images, or roll back.
# Runs on the Docker host directly (local machine or remote VPS).
#
# Usage:
#   ./scripts/deploy.sh
#   ENV_FILE=.env.prod TAG=sha-abc1234 ./scripts/deploy.sh
#   ENV_FILE=.env.prod ./scripts/deploy.sh --reload-env
#   ENV_FILE=.env.prod NO_CACHE=true ./scripts/deploy.sh --upgrade-app
#   ENV_FILE=.env.prod ./scripts/deploy.sh --rollback sha-abc1234

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${ENV_FILE:-.env}"
TAG="${TAG:-}"
KEEP_RELEASES="${KEEP_RELEASES:-5}"
NO_CACHE="${NO_CACHE:-false}"
ACTION="deploy"
ROLLBACK_TAG=""

case "${1:-}" in
  "") ;;
  --rollback)
    ACTION="rollback"
    ROLLBACK_TAG="${2:?Missing tag for --rollback (e.g. sha-abc1234)}"
    ;;
  --reload-env)
    ACTION="reload-env"
    ;;
  --upgrade-app)
    ACTION="upgrade-app"
    ;;
  *)
    echo "Unknown option: $1" >&2
    exit 1
    ;;
esac

cd "${ROOT_DIR}"

if [[ ! -f "${ENV_FILE}" ]]; then
  echo "ERROR: ${ENV_FILE} not found. Copy .env.prod.example to ${ENV_FILE} and fill secrets first." >&2
  exit 1
fi

is_cloudflared_stopped() {
  [[ -n "$(docker compose --env-file "${ENV_FILE}" ps --status exited -q cloudflared 2>/dev/null || true)" ]]
}

wait_for_backend() {
  local label="$1"
  echo "==> [deploy] Verifying backend health (${label})..."
  for _ in $(seq 1 15); do
    if docker compose --env-file "${ENV_FILE}" exec -T backend wget -qO- http://127.0.0.1:8080/healthz >/dev/null 2>&1; then
      echo "==> [deploy] ${label} is healthy."
      return 0
    fi
    sleep 2
  done

  echo "ERROR: Backend healthcheck failed for ${label}" >&2
  docker compose --env-file "${ENV_FILE}" logs --tail=50 backend || true
  return 1
}

print_rollback_hint() {
  if [[ -f "${ROOT_DIR}/.last_release_tag" ]]; then
    local last_tag
    last_tag="$(tr -d '[:space:]' < "${ROOT_DIR}/.last_release_tag")"
    if [[ -n "${last_tag}" ]]; then
      echo "HINT: Roll back to the previous release with: ENV_FILE=${ENV_FILE} ./scripts/deploy.sh --rollback ${last_tag}" >&2
    fi
  fi
}

prune_old_images() {
  local repo="$1"
  local keep="$2"
  local current_tag="$3"
  local count=0
  local img_tag

  if ! [[ "${keep}" =~ ^[0-9]+$ ]] || (( keep <= 0 )); then
    return 0
  fi

  # List tags newest-first (docker images default order), skipping latest and current_tag.
  while IFS= read -r img_tag; do
    [[ -z "${img_tag}" || "${img_tag}" == "<none>" || "${img_tag}" == "latest" || "${img_tag}" == "${current_tag}" ]] && continue
    count=$((count + 1))
    if (( count >= keep )); then
      echo "==> [deploy] Pruning old image ${repo}:${img_tag}..."
      docker rmi "${repo}:${img_tag}" >/dev/null 2>&1 || true
    fi
  done < <(docker images "${repo}" --format '{{.Tag}}' | awk '!seen[$0]++')
}

finalize_release() {
  local tag="$1"
  docker tag "3at-backend:${tag}" "3at-backend:latest"
  docker tag "3at-frontend:${tag}" "3at-frontend:latest"
  printf '%s\n' "${tag}" > "${ROOT_DIR}/.last_release_tag"
  prune_old_images "3at-backend" "${KEEP_RELEASES}" "${tag}"
  prune_old_images "3at-frontend" "${KEEP_RELEASES}" "${tag}"
  docker image prune -f || true
}

if [[ "${ACTION}" == "reload-env" ]]; then
  LAST_TAG=""
  if [[ -f "${ROOT_DIR}/.last_release_tag" ]]; then
    LAST_TAG="$(tr -d '[:space:]' < "${ROOT_DIR}/.last_release_tag")"
  fi
  if [[ -n "${LAST_TAG}" ]]; then
    export BACKEND_IMAGE="3at-backend:${LAST_TAG}"
    export FRONTEND_IMAGE="3at-frontend:${LAST_TAG}"
  fi
  if is_cloudflared_stopped; then
    echo "==> [reload-env] cloudflared is stopped (maintenance window); reloading mysql, redis, backend, web without starting cloudflared."
    docker compose --env-file "${ENV_FILE}" up -d --no-build mysql redis backend web
  else
    docker compose --env-file "${ENV_FILE}" up -d --no-build
  fi
  exit 0
fi

if [[ "${ACTION}" == "rollback" ]]; then
  if ! docker image inspect "3at-backend:${ROLLBACK_TAG}" >/dev/null 2>&1; then
    echo "ERROR: Local image 3at-backend:${ROLLBACK_TAG} not found." >&2
    exit 1
  fi
  if ! docker image inspect "3at-frontend:${ROLLBACK_TAG}" >/dev/null 2>&1; then
    echo "ERROR: Local image 3at-frontend:${ROLLBACK_TAG} not found." >&2
    exit 1
  fi

  echo "==> [deploy] Rolling back to ${ROLLBACK_TAG} using ${ENV_FILE}..."
  export BACKEND_IMAGE="3at-backend:${ROLLBACK_TAG}"
  export FRONTEND_IMAGE="3at-frontend:${ROLLBACK_TAG}"
  if ! docker compose --env-file "${ENV_FILE}" up -d --no-build --remove-orphans backend web; then
    echo "ERROR: docker compose up failed during rollback to ${ROLLBACK_TAG}" >&2
    docker compose --env-file "${ENV_FILE}" logs --tail=50 backend || true
    exit 1
  fi
  wait_for_backend "rollback ${ROLLBACK_TAG}"
  docker tag "3at-backend:${ROLLBACK_TAG}" "3at-backend:latest"
  docker tag "3at-frontend:${ROLLBACK_TAG}" "3at-frontend:latest"
  printf '%s\n' "${ROLLBACK_TAG}" > "${ROOT_DIR}/.last_release_tag"
  exit 0
fi

TS="$(date +%Y%m%d%H%M%S)"
if [[ "${ACTION}" == "upgrade-app" ]]; then
  if [[ -z "${TAG}" ]]; then
    if GIT_SHA="$(git -C "${ROOT_DIR}" rev-parse --short HEAD 2>/dev/null)"; then
      TAG="upgrade-${GIT_SHA}-${TS}"
    else
      TAG="upgrade-${TS}"
    fi
  fi

  BUILD_ARGS=(--pull)
  if [[ "${NO_CACHE}" == "true" ]]; then
    BUILD_ARGS+=(--no-cache)
  fi

  echo "==> [upgrade-app] Pulling latest cloudflared image..."
  docker compose --env-file "${ENV_FILE}" pull cloudflared

  echo "==> [upgrade-app] Rebuilding backend and web with fresh base images (${TAG})..."
  export BACKEND_IMAGE="3at-backend:${TAG}"
  export FRONTEND_IMAGE="3at-frontend:${TAG}"
  docker compose --env-file "${ENV_FILE}" build "${BUILD_ARGS[@]}" backend web

  UP_SERVICES=(backend web cloudflared)
  if is_cloudflared_stopped; then
    echo "==> [upgrade-app] cloudflared is stopped (maintenance window); recreating backend and web without starting cloudflared."
    UP_SERVICES=(backend web)
  else
    echo "==> [upgrade-app] Recreating stateless services (backend, web, cloudflared)..."
  fi
  if ! docker compose --env-file "${ENV_FILE}" up -d --remove-orphans "${UP_SERVICES[@]}"; then
    echo "ERROR: docker compose up failed during app image upgrade ${TAG}" >&2
    print_rollback_hint
    exit 1
  fi

  if ! wait_for_backend "app image upgrade ${TAG}"; then
    print_rollback_hint
    exit 1
  fi

  finalize_release "${TAG}"
  echo "==> [upgrade-app] Complete (${TAG}). MySQL and Redis were left untouched."
  exit 0
fi

# Default ACTION == deploy
if [[ -z "${TAG}" ]]; then
  if GIT_SHA="$(git -C "${ROOT_DIR}" rev-parse --short HEAD 2>/dev/null)"; then
    if [[ -e "${ROOT_DIR}/.git" && -n "$(git -C "${ROOT_DIR}" status --porcelain 2>/dev/null)" ]]; then
      TAG="sha-${GIT_SHA}-dirty-${TS}"
    else
      TAG="sha-${GIT_SHA}-${TS}"
    fi
  else
    TAG="ts-${TS}"
  fi
fi

echo "==> [deploy] Building tagged images (${TAG}) using ${ENV_FILE}..."
export BACKEND_IMAGE="3at-backend:${TAG}"
export FRONTEND_IMAGE="3at-frontend:${TAG}"

docker compose --env-file "${ENV_FILE}" build backend web

if is_cloudflared_stopped; then
  echo "==> [deploy] cloudflared is stopped (maintenance window); ensuring mysql, redis, backend, web without starting cloudflared."
  UP_CMD=(docker compose --env-file "${ENV_FILE}" up -d --remove-orphans mysql redis backend web)
else
  UP_CMD=(docker compose --env-file "${ENV_FILE}" up -d --remove-orphans)
fi

if ! "${UP_CMD[@]}"; then
  echo "ERROR: docker compose up failed for release ${TAG}" >&2
  docker compose --env-file "${ENV_FILE}" logs --tail=50 backend || true
  print_rollback_hint
  exit 1
fi

if ! wait_for_backend "release ${TAG}"; then
  print_rollback_hint
  exit 1
fi

finalize_release "${TAG}"
