.DEFAULT_GOAL := help

.PHONY: help dev dev-seed stripe-listen frontend-install frontend-dev frontend-build frontend-test frontend-typecheck backend-dev backend-dev-seed backend-db backend-test backend-build check

help:
	@printf "3at Local Dev Makefile\n\n"
	@printf "Local Dev:\n"
	@printf "  dev                 Start frontend & backend dev servers\n"
	@printf "  dev-seed            Start dev servers and seed demo menu when empty\n"
	@printf "  stripe-listen       Forward Stripe test webhooks to local backend\n"
	@printf "  frontend-*          install | dev | build | test | typecheck\n"
	@printf "  backend-*           dev | dev-seed | db | test | build\n"
	@printf "  check               Run local frontend typecheck/tests & backend vet/build/tests\n\n"
	@printf "Deployment & Ops targets live in deploy/Makefile:\n"
	@printf "  make -f deploy/Makefile help\n"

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

check:
	./scripts/check.sh
