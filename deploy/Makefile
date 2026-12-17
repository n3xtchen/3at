.DEFAULT_GOAL := help
.NOTPARALLEL:

.PHONY: help check sync diff-env push-env redeploy deploy release reload-nginx reload-env tunnel-stop tunnel-start import-menu rollback upgrade-app-images upgrade-db-images

ROOT_DIR := $(abspath $(dir $(lastword $(MAKEFILE_LIST)))/..)

# Deployment defaults: omit VPS_HOST to run locally, or set VPS_HOST=1.2.3.4 to run over SSH.
ifeq ($(strip $(VPS_HOST)),)
ENV_FILE ?= .env
else
ENV_FILE ?= .env.prod
endif
LOCAL_ENV_FILE ?= $(HOME)/.config/3at/.env.prod
VPS_USER ?= root
VPS_PORT ?= 22
VPS_DEPLOY_DIR ?= /opt/3at
SSH_OPTS = -p $(VPS_PORT) -o StrictHostKeyChecking=accept-new

define run_target
	$(if $(strip $(VPS_HOST)),ssh $(SSH_OPTS) "$(VPS_USER)@$(strip $(VPS_HOST))" "cd '$(VPS_DEPLOY_DIR)' && $(1)",cd "$(ROOT_DIR)" && $(1))
endef

help:
	@printf "3at Deployment & Ops Makefile (usage: make -f deploy/Makefile <target> [VPS_HOST=<ip> VPS_USER=root])\n\n"
	@printf "Release & Ops:\n"
	@printf "  check               Run local frontend typecheck/tests & backend vet/build/tests\n"
	@printf "  sync                Rsync code to VPS (excludes .env*, data/, backups/)\n"
	@printf "  diff-env            Diff LOCAL_ENV_FILE (~/.config/3at/.env.prod) against remote ENV_FILE\n"
	@printf "  push-env            Backup remote ENV_FILE and atomically push LOCAL_ENV_FILE (YES=true to skip prompt)\n"
	@printf "  release             Standard release: check -> sync (if VPS_HOST) -> redeploy\n"
	@printf "  deploy              Fast deploy without check: sync (if VPS_HOST) -> redeploy\n"
	@printf "  redeploy            Build & restart on target host without syncing code\n"
	@printf "  reload-nginx        Sync (if VPS_HOST) then test & hot-reload Nginx in web container\n"
	@printf "  reload-env          Apply .env changes without rebuilding images\n"
	@printf "  tunnel-stop         Stop cloudflared to close public traffic (maintenance)\n"
	@printf "  tunnel-start        Start cloudflared to restore public traffic\n"
	@printf "  rollback TAG=<tag>  Roll back backend and web to a local image tag\n"
	@printf "  import-menu         Idempotently import /data/menu.xlsx in backend container\n"
	@printf "  upgrade-app-images  Pull cloudflared & rebuild backend/web base images (NO_CACHE=true)\n"
	@printf "  upgrade-db-images   Backup MySQL, then pull & recreate mysql/redis containers\n"

check:
	cd "$(ROOT_DIR)" && ./scripts/check.sh

sync:
	cd "$(ROOT_DIR)" && VPS_HOST="$(VPS_HOST)" VPS_USER="$(VPS_USER)" VPS_PORT="$(VPS_PORT)" VPS_DEPLOY_DIR="$(VPS_DEPLOY_DIR)" ./scripts/sync.sh

diff-env:
	cd "$(ROOT_DIR)" && VPS_HOST="$(VPS_HOST)" VPS_USER="$(VPS_USER)" VPS_PORT="$(VPS_PORT)" VPS_DEPLOY_DIR="$(VPS_DEPLOY_DIR)" ENV_FILE="$(ENV_FILE)" LOCAL_ENV_FILE="$(LOCAL_ENV_FILE)" ./scripts/env-sync.sh diff

push-env:
	cd "$(ROOT_DIR)" && VPS_HOST="$(VPS_HOST)" VPS_USER="$(VPS_USER)" VPS_PORT="$(VPS_PORT)" VPS_DEPLOY_DIR="$(VPS_DEPLOY_DIR)" ENV_FILE="$(ENV_FILE)" LOCAL_ENV_FILE="$(LOCAL_ENV_FILE)" YES="$(YES)" ./scripts/env-sync.sh push

redeploy:
	$(call run_target,ENV_FILE='$(ENV_FILE)' $(if $(TAG),TAG='$(TAG)') $(if $(KEEP_RELEASES),KEEP_RELEASES='$(KEEP_RELEASES)') ./scripts/deploy.sh)

deploy: $(if $(strip $(VPS_HOST)),sync) redeploy

release: check deploy

reload-nginx: $(if $(strip $(VPS_HOST)),sync)
	$(call run_target,docker compose --env-file '$(ENV_FILE)' exec -T web nginx -t && docker compose --env-file '$(ENV_FILE)' exec -T web nginx -s reload)

reload-env:
	$(call run_target,ENV_FILE='$(ENV_FILE)' ./scripts/deploy.sh --reload-env)

tunnel-stop:
	$(call run_target,docker compose --env-file '$(ENV_FILE)' stop cloudflared)

tunnel-start:
	$(call run_target,docker compose --env-file '$(ENV_FILE)' start cloudflared)

import-menu:
	$(call run_target,ENV_FILE='$(ENV_FILE)' $(if $(MENU_FILE),MENU_FILE='$(MENU_FILE)') $(if $(IMAGE_MAP),IMAGE_MAP='$(IMAGE_MAP)') $(if $(STRICT),STRICT='$(STRICT)') ./scripts/import-menu.sh)

rollback:
	@test -n "$(TAG)" || (echo "ERROR: Set TAG (e.g. make -f deploy/Makefile rollback TAG=sha-abc1234 [VPS_HOST=1.2.3.4])" >&2; exit 1)
	$(call run_target,ENV_FILE='$(ENV_FILE)' ./scripts/deploy.sh --rollback '$(TAG)')

upgrade-app-images:
	$(call run_target,ENV_FILE='$(ENV_FILE)' $(if $(TAG),TAG='$(TAG)') $(if $(NO_CACHE),NO_CACHE='$(NO_CACHE)') $(if $(KEEP_RELEASES),KEEP_RELEASES='$(KEEP_RELEASES)') ./scripts/deploy.sh --upgrade-app)

upgrade-db-images:
	$(call run_target,ENV_FILE='$(ENV_FILE)' $(if $(BACKUP_DIR),BACKUP_DIR='$(BACKUP_DIR)') $(if $(SKIP_BACKUP),SKIP_BACKUP='$(SKIP_BACKUP)') ./scripts/upgrade-images.sh db)
