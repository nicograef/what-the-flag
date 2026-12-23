# In a recipe, $$ escapes the $ so the shell expands it, not make. A make variable
# holding shell output needs $(shell ...); `VAR := $$(cmd)` stores the literal text.

# `-include` lets `make check` run without .env.
-include .env
export

# An explicit -f beats the COMPOSE_FILE a server's .env sets for plain `docker compose`.
COMPOSE_DEV = docker compose -f docker-compose.yml
COMPOSE_PROD = docker compose -f docker-compose.prod.yml

BACKEND_DIR ?= backend
FRONTEND_DIR ?= frontend

# >>> stack: database
.PHONY: db

db:            ## Start database container
	$(COMPOSE_DEV) up postgres
# <<< stack: database

# >>> stack: go
.PHONY: be

be:            ## Start backend on :8080
	cd $(BACKEND_DIR) && go run ./cmd/what-the-flag
# <<< stack: go

# >>> stack: frontend
.PHONY: fe

fe:            ## Start frontend dev server
	cd $(FRONTEND_DIR) && pnpm dev
# <<< stack: frontend

# `check` runs `check-<area>` for each area scripts/changed-areas.sh selects from scripts/areas.
# `check-all` runs every area plus the audits; the audits stay out of `check`, so a new advisory
# cannot turn a push red without a code change. `be-integration` and `e2e` mirror CI jobs;
# upgrade-path, pins and secrets run only in CI.
# The draft tool's prompts are model input, not prose: an edit changes the contract and redrafts every call.

# The digest is the image index of the release; update it together with the version.
ACTIONLINT_IMAGE := rhysd/actionlint:1.7.12@sha256:b1934ee5f1c509618f2508e6eb47ee0d3520686341fec936f3b79331f9315667

.PHONY: check check-all check-docs check-ci check-e2e hooks

# The selector runs in the recipe, not in $(shell): its failure then stops make.
# A green run on a clean tree stamps HEAD; scripts/pre-push.sh then pushes that commit ungated.
# It stamps only the HEAD it started on. `make -n` runs these recipes too, as they name $(MAKE), and must not stamp.
CLEAN_HEAD = $$([ -n "$$(git status --porcelain)" ] || git rev-parse HEAD)
DRY_RUN_FLAG = $(findstring n,$(firstword -$(MAKEFLAGS)))
STAMP_CHECK = [ -n "$(DRY_RUN_FLAG)" ] || [ -z "$$head" ] || [ "$$head" != "$(CLEAN_HEAD)" ] || \
	  echo "$$head" > "$$(git rev-parse --git-path check-stamp)"
check:         ## Run the checks of the areas changed since origin/main, dirty tree and untracked files included
	@head="$(CLEAN_HEAD)"; \
	areas="$$(scripts/changed-areas.sh)" || exit 1; \
	targets="$$(for a in $$areas; do printf 'check-%s ' "$$a"; done)"; \
	echo "check: $${targets:-no area changed}"; \
	if [ -n "$$areas" ]; then $(MAKE) --no-print-directory $$targets || exit 1; fi; \
	$(STAMP_CHECK)

check-all:     ## Run the checks of every area; the gate for critical changes and releases
	@head="$(CLEAN_HEAD)"; \
	areas="$$(scripts/changed-areas.sh --list)" || exit 1; \
	$(MAKE) --no-print-directory $$(for a in $$areas; do printf 'check-%s ' "$$a"; done) || exit 1; \
	$(STAMP_CHECK)

# The prose scan runs a handbook clone's script; CI's docs job checks one out and passes its path.
HANDBOOK ?= $(HOME)/r/handbook
check-docs:    ## Docs: prettier, prose caps and history words of the Markdown (prose scan needs a handbook clone)
	cd $(FRONTEND_DIR) && pnpm install --frozen-lockfile
	cd $(FRONTEND_DIR) && pnpm exec prettier --check ../*.md ../docs
	@if [ -x "$(HANDBOOK)/plugin/scripts/check-docs.sh" ]; then \
	  git ls-files -z '*.md' ':!backend/cmd/contentdraft/prompts' | xargs -0 -r "$(HANDBOOK)/plugin/scripts/check-docs.sh"; \
	else echo "check-docs: no handbook clone at $(HANDBOOK); docs scan skipped"; fi

check-ci:      ## CI: actionlint over .github/workflows (needs Docker)
	docker run --rm --network none --user "$$(id -u):$$(id -g)" -v "$$PWD:/repo:ro" -w /repo $(ACTIONLINT_IMAGE) -color

# The production stack takes minutes to build, so the e2e area runs only in CI's e2e job.
check-e2e:     ## E2E: runs in CI's e2e job; `make e2e` runs it locally
	@echo "check-e2e: CI's e2e job builds the production stack and runs the smoke checks"

# --git-path resolves core.hooksPath and a linked worktree's shared hooks dir. Run it from the
# main checkout: the link is absolute, and a removed worktree would leave it dangling.
hooks:         ## Install the pre-push hook; refuses to replace a foreign one
	@hook="$$(git rev-parse --path-format=absolute --git-path hooks)/pre-push"; \
	src="$$(git rev-parse --show-toplevel)/scripts/pre-push.sh"; \
	case "$$(readlink "$$hook")" in \
	  */scripts/pre-push.sh) echo "hooks: $$hook already links to $$(readlink "$$hook")" ;; \
	  *) if [ -e "$$hook" ] || [ -L "$$hook" ]; then \
	       echo "hooks: $$hook is not ours; move it aside first" >&2; exit 1; \
	     fi; \
	     mkdir -p "$$(dirname "$$hook")" && ln -s "$$src" "$$hook" && echo "hooks: $$hook -> $$src" ;; \
	esac

# >>> stack: go
.PHONY: check-backend check-database be-preflight be-audit
check-all: be-audit
# sqlc diff reads the schema, so a migration runs the Go gate, as backend-ci does in CI.
check-database: check-backend ## Database: the Go gate; CI's integration and upgrade-path jobs apply the migrations

# Runs before anything that starts the go command: a toolchain line would make it download first.
be-preflight:
	cd $(BACKEND_DIR) && { ! grep -q '^toolchain ' go.mod || { echo 'go.mod has a toolchain line: run go get toolchain@none'; exit 1; }; }
	! git grep --untracked -n '^//go:build' -- '*.go' | grep -v ':1://go:build integration$$'

check-backend: be-preflight data-check ## Backend: Go gate (modules, generated code, vet, lint and format, build, tests)
	cd $(BACKEND_DIR) && go mod verify
	cd $(BACKEND_DIR) && go mod tidy -diff
	cd $(BACKEND_DIR) && go tool sqlc diff
	cd $(BACKEND_DIR) && go vet ./...
	cd $(BACKEND_DIR) && golangci-lint run
	cd $(BACKEND_DIR) && go build ./...
	cd $(BACKEND_DIR) && go test -shuffle=on -race ./...

# The scan runs on the Go release go.mod names: a newer local one hides its standard-library advisories.
be-audit:      ## Backend: vulnerabilities the module's code can reach
	cd $(BACKEND_DIR) && GOTOOLCHAIN="go$$(go list -m -f '{{.GoVersion}}')" go tool govulncheck ./...

.PHONY: be-integration

be-integration: ## Backend: integration tests against the `make db` database (TEST_ARGS passes go test flags)
	cd $(BACKEND_DIR) && go test -tags=integration -count=1 -shuffle=on -race $(TEST_ARGS) ./...

.PHONY: data data-check data-review content-judge content-export content-ingest content-count

CONTENT_MODEL ?= claude-opus-5-5

data:          ## Regenerate the country dataset, flags, derived facts and phrase sets from data/
	cd $(BACKEND_DIR) && go run ./cmd/importdata

data-check: be-preflight ## Fail when a generated file differs from the importer's output or a judgement fails the gate
	cd $(BACKEND_DIR) && go run ./cmd/importdata -check

data-review:   ## Print one fixed-seed question per case and every unjudged content item as Markdown
	cd $(BACKEND_DIR) && go run ./cmd/datareview -root ..

# STATUS and IDS reach the shell only as quoted variables (the top-level `export`), never as recipe text.
content-judge: ## Stamp judgements in a curated file (STATUS=accepted|rejected|edited IDS=<glob>)
	@test -n "$$STATUS" && test -n "$$IDS" \
	  || { echo 'Error: set STATUS=accepted|rejected|edited and IDS=<id or glob>' >&2; exit 1; }
	cd $(BACKEND_DIR) && go run ./cmd/importdata -judge="$$STATUS" -ids="$$IDS"

# SCOPE and DIR reach the shell only as quoted variables; a relative DIR is relative to the directory make runs in.
content-dir = case "$$DIR" in /*) dir="$$DIR" ;; *) dir="$(CURDIR)/$$DIR" ;; esac

# Only a REDRAFT on the make command line redrafts; one from .env or the shell environment does not.
content-export: ## Write each draft call's request to DIR for Claude Code agents (SCOPE=<codes>, DIR=<path>, REDRAFT=1 re-asks unchanged countries)
	@test -n "$$SCOPE" && test -n "$$DIR" || { echo 'Error: set SCOPE=<country codes> and DIR=<path>' >&2; exit 1; }
	$(content-dir); cd $(BACKEND_DIR) && go run ./cmd/contentdraft -scope="$$SCOPE" \
	  -redraft=$(if $(filter command line,$(origin REDRAFT)),"$$REDRAFT",0) -export="$$dir"

content-ingest: ## Run the agents' replies in the export's DIR through the batch checks (DIR=<path>)
	@test -n "$$DIR" || { echo 'Error: set DIR=<path>' >&2; exit 1; }
	$(content-dir); cd $(BACKEND_DIR) && go run ./cmd/contentdraft -model="$$CONTENT_MODEL" -replies="$$dir"

# MIN reaches the shell only as a quoted variable.
content-count: ## Print each pool country's shipped facts, fewest first, and the codes below MIN (default 3)
	cd $(BACKEND_DIR) && go run ./cmd/contentdraft -count -min="$${MIN:-3}"
# <<< stack: go

# >>> stack: frontend
.PHONY: check-frontend fe-audit
check-all: fe-audit

check-frontend: ## Frontend: pnpm gate (install, format, lint, types, tests, build)
	cd $(FRONTEND_DIR) && pnpm install --frozen-lockfile
	cd $(FRONTEND_DIR) && pnpm run format:check
	cd $(FRONTEND_DIR) && pnpm run lint
	cd $(FRONTEND_DIR) && pnpm run typecheck
	cd $(FRONTEND_DIR) && pnpm run test
	cd $(FRONTEND_DIR) && pnpm run build

# Reads pnpm-lock.yaml, so no install. Blocking from "high" upward.
fe-audit:      ## Frontend: known vulnerabilities in pnpm-lock.yaml
	cd $(FRONTEND_DIR) && pnpm audit --audit-level high
# <<< stack: frontend

.PHONY: e2e

e2e:           ## Build the production stack, serve it with local TLS and run scripts/smoke.sh against it
	scripts/e2e-stack.sh scripts/smoke.sh

.PHONY: up down logs

up:            ## Start all services locally
	$(COMPOSE_DEV) up --build

down:          ## Stop local services
	$(COMPOSE_DEV) down

logs:          ## Follow logs
	$(COMPOSE_DEV) logs -f

.PHONY: prod-deploy prod-down prod-logs

prod-deploy:   ## First deploy or update to the pinned tags (downgrade guard, backup, health and HTTPS poll)
	./scripts/prod-init.sh

prod-down:     ## Stop production stack
	$(COMPOSE_PROD) down

prod-logs:     ## Follow production logs
	$(COMPOSE_PROD) logs -f

.PHONY: prod-stats prod-hide

prod-stats:    ## Print the owner statistics of database/stats.sql from production
	$(PSQL_PROD) < database/stats.sql

prod-hide:     ## Hide every run of a run's or share's player from the leaderboard and every share link (RUN=<run or share id>)
	$(call hide-run,$(PSQL_PROD))

.PHONY: prod-ship

PROD_DIR ?= /opt/what-the-flag

# A recipe line naming `$(MAKE)` runs even under `make -n`, so make's path travels as MAKE_BIN.
MAKE_BIN := $(MAKE)

# VERSION, DOMAIN, PROD_DIR, DRY_RUN and MAKE_BIN reach the script through the top-level `export`.
prod-ship:     ## Release, pin and deploy in one go: tag, wait for the images, pin, deploy PROD_DIR, poll health (VERSION=X.Y.Z DOMAIN=<host>; DRY_RUN=1 prints the changes)
	./scripts/prod-ship.sh

# >>> stack: database
.PHONY: db-shell

db-shell:      ## Open psql shell in running PostgreSQL container
	$(COMPOSE_DEV) exec postgres psql -U $(POSTGRES_USER) -d $(POSTGRES_DB)

.PHONY: db-migrate

# `up -d --wait` starts postgres first when `make db` is not running.
# --no-recreate and --no-deps leave a running postgres container alone: a POSTGRES_DB other than
# its own would otherwise make compose recreate it under every other connection.
db-migrate:    ## Apply pending migrations to the `make db` database
	$(COMPOSE_DEV) up -d --wait --no-recreate postgres
	$(COMPOSE_DEV) run --rm --no-deps --build migrate

# -T reads SQL from stdin.
PSQL_DEV = $(COMPOSE_DEV) exec -T postgres psql -U $(POSTGRES_USER) -d $(POSTGRES_DB) -v ON_ERROR_STOP=1
PSQL_PROD = $(COMPOSE_PROD) exec -T postgres psql -U $(POSTGRES_USER) -d $(POSTGRES_DB) -v ON_ERROR_STOP=1

# $(1) is the psql command.
# RUN reaches the shell only as the quoted variable "$$RUN" (the top-level `export`), never as recipe text.
define hide-run
@printf '%s' "$$RUN" | tr '\n' ' ' | grep -Eqi '^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$$' \
  || { printf "Error: set RUN=<uuid> (got '%s')\n" "$$RUN" >&2; exit 1; }
@echo "UPDATE runs SET hidden = true WHERE player_id IN (SELECT player_id FROM runs WHERE :'run' IN (id, share_id)) RETURNING id;" \
  | $(1) -qtA -v run="$$RUN" | grep . \
  || { printf 'Error: no run or share id %s\n' "$$RUN" >&2; exit 1; }
endef

.PHONY: stats hide

stats:         ## Print the owner statistics of database/stats.sql from the `make db` database
	$(PSQL_DEV) < database/stats.sql

hide:          ## Hide every run of a run's or share's player from the leaderboard and every share link (RUN=<run or share id>)
	$(call hide-run,$(PSQL_DEV))
# <<< stack: database

# Every documented target stands in exactly one CLASS_* list, and `make help` prints the
# lists as its sections. A target in none prints under UNCLASSIFIED.
CLASS_developer := db be fe check-backend check-database be-audit be-integration data data-check data-review content-judge content-export content-ingest content-count check-frontend fe-audit check check-all check-docs check-ci check-e2e hooks e2e up down logs db-shell db-migrate stats hide help
CLASS_production := prod-deploy prod-down prod-logs prod-stats prod-hide prod-ship

HELP_WIDTH ?= 96

.PHONY: help

# `$(firstword $(MAKEFILE_LIST))`, not the whole list: `include .env` would put `.env` in it.
help:          ## Show every target, by class (HELP_WIDTH=<n> moves the wrap column)
	@grep -hE '^[a-zA-Z0-9_-]+:.*##' $(firstword $(MAKEFILE_LIST)) \
	  | awk -v width=$(HELP_WIDTH) \
	        -v developer='$(CLASS_developer)' -v production='$(CLASS_production)' \
	        -f scripts/make-help.awk

.DEFAULT_GOAL := help
