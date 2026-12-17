#!/usr/bin/env bash
set -euo pipefail

# Pre-release local checks for frontend and backend.
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

echo "==> [check] Running frontend typecheck and unit tests..."
(cd "${ROOT_DIR}/frontend" && npm run typecheck && npm run test:run)

echo "==> [check] Running backend vet, build, and unit tests..."
(cd "${ROOT_DIR}/backend" && go vet ./... && go build ./... && go test ./internal/config/... ./internal/dto/... ./internal/handler/... ./internal/importer/... ./internal/infrastructure/... ./internal/router/... ./internal/service/...)

echo "==> [check] All checks passed."
