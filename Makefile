.PHONY: dev stripe-listen frontend-install frontend-dev frontend-build frontend-test frontend-typecheck backend-dev backend-db backend-test backend-build

dev:
	./scripts/dev.sh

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

backend-db:
	cd backend && go run ./cmd/db

backend-test:
	cd backend && go test ./...

backend-build:
	cd backend && go build ./...
