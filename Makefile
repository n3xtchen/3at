.PHONY: frontend-install frontend-dev frontend-build frontend-test frontend-typecheck backend-dev backend-db backend-test backend-build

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
