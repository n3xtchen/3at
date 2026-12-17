#!/usr/bin/env bash
set -euo pipefail

# Compare or push local production env file to remote VPS (one-way sync).
# Keeps the source of truth outside the Git repo (default: ~/.config/3at/.env.prod).
#
# Usage:
#   VPS_HOST=1.2.3.4 ./scripts/env-sync.sh diff
#   VPS_HOST=1.2.3.4 ENV_FILE=.env.prod ./scripts/env-sync.sh push
#   VPS_HOST=1.2.3.4 LOCAL_ENV_FILE=~/.config/3at/.env.prod YES=true ./scripts/env-sync.sh push

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ACTION="${1:-}"
VPS_HOST="${VPS_HOST:?Set VPS_HOST (e.g. VPS_HOST=1.2.3.4)}"
VPS_USER="${VPS_USER:-root}"
VPS_PORT="${VPS_PORT:-22}"
VPS_DEPLOY_DIR="${VPS_DEPLOY_DIR:-/opt/3at}"
ENV_FILE="${ENV_FILE:-.env.prod}"
LOCAL_ENV_FILE="${LOCAL_ENV_FILE:-${HOME}/.config/3at/.env.prod}"
YES="${YES:-false}"

SSH_OPTS=(-p "${VPS_PORT}" -o StrictHostKeyChecking=accept-new)
REMOTE="${VPS_USER}@${VPS_HOST}"
REMOTE_PATH="${VPS_DEPLOY_DIR}/${ENV_FILE}"
EXAMPLE_FILE="${ROOT_DIR}/.env.prod.example"

usage() {
  echo "Usage: VPS_HOST=<ip> $0 <diff|push>" >&2
  exit 1
}

[[ "${ACTION}" == "diff" || "${ACTION}" == "push" ]] || usage

if [[ ! -f "${LOCAL_ENV_FILE}" ]]; then
  echo "ERROR: Local env file not found: ${LOCAL_ENV_FILE}" >&2
  echo "HINT: Create it from .env.prod.example (outside the repo), or pass LOCAL_ENV_FILE=/path/to/.env.prod" >&2
  exit 1
fi

if [[ ! -s "${LOCAL_ENV_FILE}" ]]; then
  echo "ERROR: Local env file is empty: ${LOCAL_ENV_FILE}" >&2
  exit 1
fi

# Warn if any active keys from .env.prod.example are missing in LOCAL_ENV_FILE.
check_missing_keys() {
  [[ -f "${EXAMPLE_FILE}" ]] || return 0
  local missing=()
  local key
  while IFS= read -r key; do
    [[ -z "${key}" ]] && continue
    if ! grep -Eq "^[[:space:]]*${key}=" "${LOCAL_ENV_FILE}"; then
      missing+=("${key}")
    fi
  done < <(awk -F= '/^[[:space:]]*[A-Za-z_][A-Za-z0-9_]*=/ { gsub(/^[[:space:]]+/, "", $1); print $1 }' "${EXAMPLE_FILE}")

  if (( ${#missing[@]} > 0 )); then
    echo "WARN: Keys present in .env.prod.example but missing from ${LOCAL_ENV_FILE}:" >&2
    printf '  - %s\n' "${missing[@]}" >&2
  fi
}

sq_escape() {
  printf "'%s'" "${1//\'/\'\\\'\'}"
}

TMP_REMOTE="$(mktemp)"
trap 'rm -f "${TMP_REMOTE}"' EXIT
chmod 600 "${TMP_REMOTE}"

REMOTE_EXISTS=true
FETCH_RC=0
ssh "${SSH_OPTS[@]}" "${REMOTE}" "test -f $(sq_escape "${REMOTE_PATH}") && cat $(sq_escape "${REMOTE_PATH}")" > "${TMP_REMOTE}" || FETCH_RC=$?
if (( FETCH_RC != 0 )); then
  if (( FETCH_RC == 255 )); then
    echo "ERROR: SSH connection failed for ${REMOTE}." >&2
    exit 255
  fi
  REMOTE_EXISTS=false
  : > "${TMP_REMOTE}"
fi

check_missing_keys

if [[ "${REMOTE_EXISTS}" == "false" ]]; then
  echo "==> [env-sync] Remote file does not exist yet: ${REMOTE}:${REMOTE_PATH}"
fi

DIFF_RC=0
DIFF_OUTPUT="$(diff -u --label "remote:${REMOTE_PATH}" --label "local:${LOCAL_ENV_FILE}" "${TMP_REMOTE}" "${LOCAL_ENV_FILE}")" || DIFF_RC=$?

if (( DIFF_RC > 1 )); then
  echo "ERROR: Failed to diff env files." >&2
  exit "${DIFF_RC}"
fi

if [[ "${ACTION}" == "diff" ]]; then
  if (( DIFF_RC == 0 )); then
    echo "==> [env-sync] No differences between ${LOCAL_ENV_FILE} and ${REMOTE}:${REMOTE_PATH}."
  else
    printf '%s\n' "${DIFF_OUTPUT}"
  fi
  exit 0
fi

# ACTION == push
if (( DIFF_RC == 0 )); then
  echo "==> [env-sync] Remote ${REMOTE}:${REMOTE_PATH} is already up to date."
  exit 0
fi

printf '%s\n' "${DIFF_OUTPUT}"
echo ""

if [[ "${YES}" != "true" ]]; then
  printf "Push %s -> %s:%s? [y/N] " "${LOCAL_ENV_FILE}" "${REMOTE}" "${REMOTE_PATH}"
  read -r REPLY
  if [[ ! "${REPLY}" =~ ^[Yy]$ ]]; then
    echo "==> [env-sync] Aborted."
    exit 0
  fi
fi

ENV_BASENAME="$(basename "${ENV_FILE}")"
TS="$(date +%Y%m%d%H%M%S)"

REMOTE_SCRIPT='
set -euo pipefail
deploy_dir="$1"
remote_path="$2"
env_basename="$3"
ts="$4"
tmp_target=""
cleanup() {
  if [[ -n "${tmp_target}" ]]; then
    rm -f "${tmp_target}"
  fi
}
trap cleanup EXIT

mkdir -p "${deploy_dir}" "${deploy_dir}/backups"
if [[ -f "${remote_path}" ]]; then
  cp -p "${remote_path}" "${deploy_dir}/backups/${env_basename}.${ts}.bak"
  chmod 600 "${deploy_dir}/backups/${env_basename}.${ts}.bak"
  env_re="$(printf "%s" "${env_basename}" | sed "s/[][\\.^$*+?(){}|]/\\\\&/g")"
  (
    cd "${deploy_dir}/backups"
    ls -1tA 2>/dev/null | grep -E "^${env_re}\.[0-9]{14}\.bak$" | tail -n +6 | while IFS= read -r old_bak; do
      rm -f -- "${old_bak}"
    done || true
  )
fi

tmp_target="$(mktemp "${deploy_dir}/.${env_basename}.tmp.XXXXXX")"
chmod 600 "${tmp_target}"
cat > "${tmp_target}"
mv "${tmp_target}" "${remote_path}"
tmp_target=""
chmod 600 "${remote_path}"
'

echo "==> [env-sync] Pushing ${LOCAL_ENV_FILE} to ${REMOTE}:${REMOTE_PATH}..."
ssh "${SSH_OPTS[@]}" "${REMOTE}" "bash -c $(sq_escape "${REMOTE_SCRIPT}") _ $(sq_escape "${VPS_DEPLOY_DIR}") $(sq_escape "${REMOTE_PATH}") $(sq_escape "${ENV_BASENAME}") $(sq_escape "${TS}")" < "${LOCAL_ENV_FILE}"

echo "==> [env-sync] Push complete (permissions 600; previous remote file backed up under backups/ if existed)."
echo "HINT: Apply changes with 'reload-env' (backend runtime vars) or 'redeploy' (frontend VITE_*/STORE_NAME)."
