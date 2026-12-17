#!/usr/bin/env bash
set -euo pipefail

# Sync source and deploy files to remote VPS (never touches .env* or data/).
#
# Usage:
#   VPS_HOST=1.2.3.4 VPS_USER=ubuntu ./scripts/sync.sh

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VPS_HOST="${VPS_HOST:?Set VPS_HOST (e.g. VPS_HOST=1.2.3.4)}"
VPS_USER="${VPS_USER:-root}"
VPS_PORT="${VPS_PORT:-22}"
VPS_DEPLOY_DIR="${VPS_DEPLOY_DIR:-/opt/3at}"

SSH_OPTS=(-p "${VPS_PORT}" -o StrictHostKeyChecking=accept-new)
REMOTE="${VPS_USER}@${VPS_HOST}"

echo "==> [sync] Ensuring remote directory ${REMOTE}:${VPS_DEPLOY_DIR}/data exists..."
ssh "${SSH_OPTS[@]}" "${REMOTE}" "mkdir -p '${VPS_DEPLOY_DIR}/data'"

echo "==> [sync] Syncing files to ${REMOTE}:${VPS_DEPLOY_DIR}..."
rsync -az --delete \
  -e "ssh ${SSH_OPTS[*]}" \
  --exclude '.git' \
  --exclude '.github' \
  --exclude '.DS_Store' \
  --exclude 'node_modules' \
  --exclude 'frontend/build' \
  --exclude 'backend/dist' \
  --include '.env*.example' \
  --exclude '.env' \
  --exclude '.env.*' \
  --exclude '.last_release_tag' \
  --exclude '/data/' \
  --exclude '/backups/' \
  "${ROOT_DIR}/" "${REMOTE}:${VPS_DEPLOY_DIR}/"

echo "==> [sync] Sync complete."
