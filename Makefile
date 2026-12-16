.PHONY: dev dev-seed stripe-listen frontend-install frontend-dev frontend-build frontend-test frontend-typecheck backend-dev backend-dev-seed backend-db backend-test backend-build check sync deploy-local deploy-remote release-local release release-fast import-menu import-menu-remote rollback-local rollback

# Deployment defaults (override via CLI, e.g. make release VPS_HOST=1.2.3.4 VPS_USER=ubuntu)
ENV_FILE ?= .env
VPS_USER ?= root
VPS_PORT ?= 22
VPS_DEPLOY_DIR ?= /opt/3at
SSH_OPTS = -p $(VPS_PORT) -o StrictHostKeyChecking=accept-new

dev:
	./scripts/dev.sh

dev-seed:
	./scripts/dev.sh --seed

stripe-listen:
	stripe listen --events payment_intent.succeeded,payment_intent.canceled,payment_intent.payment_failed --forward-to http://127.0.0.1:8080/api/v1/webhooks/stripe

frontend-install:
	npm --prefix frontend install

frontend-dev:
	npm --prefix frontend run dev

frontend-build:
	npm --prefix frontend run build

frontend-test:
	npm --prefix frontend run test:run

frontend-typecheck:
	npm --prefix frontend run typecheck

backend-dev:
	cd backend && go run ./cmd/server

backend-dev-seed:
	cd backend && go run ./cmd/server --seed

backend-db:
	cd backend && go run ./cmd/db

backend-test:
	# Uses MYSQL_TEST_DB (defaults to test_unit) to keep the runtime MYSQL_DB isolated
	cd backend && MYSQL_TEST_DB=$${MYSQL_TEST_DB:-test_unit} go test ./...

backend-build:
	cd backend && go build ./...

# ---- Release & Deployment Pipeline ----

check:
	./scripts/check.sh

sync:
	VPS_HOST="$(VPS_HOST)" VPS_USER="$(VPS_USER)" VPS_PORT="$(VPS_PORT)" VPS_DEPLOY_DIR="$(VPS_DEPLOY_DIR)" ./scripts/sync.sh

deploy-local:
	ENV_FILE="$(ENV_FILE)" ./scripts/deploy.sh

deploy-remote:
	@test -n "$(VPS_HOST)" || (echo "ERROR: Set VPS_HOST (e.g. make deploy-remote VPS_HOST=1.2.3.4)" >&2; exit 1)
	@TAG="sha-$$(git rev-parse --short HEAD 2>/dev/null || date +%Y%m%d%H%M%S)"; \
	ssh $(SSH_OPTS) "$(VPS_USER)@$(VPS_HOST)" "cd '$(VPS_DEPLOY_DIR)' && ENV_FILE='$(ENV_FILE)' TAG='$$TAG' ./scripts/deploy.sh"

release-local: check deploy-local

release: check sync deploy-remote

release-fast: sync deploy-remote

import-menu:
	ENV_FILE="$(ENV_FILE)" ./scripts/import-menu.sh

import-menu-remote:
	@test -n "$(VPS_HOST)" || (echo "ERROR: Set VPS_HOST (e.g. make import-menu-remote VPS_HOST=1.2.3.4)" >&2; exit 1)
	ssh $(SSH_OPTS) "$(VPS_USER)@$(VPS_HOST)" "cd '$(VPS_DEPLOY_DIR)' && ENV_FILE='$(ENV_FILE)' ./scripts/import-menu.sh"

rollback-local:
	@test -n "$(TAG)" || (echo "ERROR: Set TAG (e.g. make rollback-local TAG=sha-abc1234)" >&2; exit 1)
	ENV_FILE="$(ENV_FILE)" ./scripts/deploy.sh --rollback "$(TAG)"

rollback:
	@test -n "$(VPS_HOST)" || (echo "ERROR: Set VPS_HOST (e.g. make rollback VPS_HOST=1.2.3.4 TAG=sha-abc1234)" >&2; exit 1)
	@test -n "$(TAG)" || (echo "ERROR: Set TAG (e.g. make rollback VPS_HOST=1.2.3.4 TAG=sha-abc1234)" >&2; exit 1)
	ssh $(SSH_OPTS) "$(VPS_USER)@$(VPS_HOST)" "cd '$(VPS_DEPLOY_DIR)' && ENV_FILE='$(ENV_FILE)' ./scripts/deploy.sh --rollback '$(TAG)'"
