# ID — run `make` for the list of targets.

SHELL         := bash
.SHELLFLAGS   := -eu -o pipefail -c
.DEFAULT_GOAL := help
.DELETE_ON_ERROR:
MAKEFLAGS     += --no-print-directory

APPS    := admin id docs
# Not ./...: that walks into web/*/node_modules.
PKGS    := . ./cmd/... ./internal/... ./i18n/... ./tests/...
GO_DIRS := cmd internal i18n tests layers_test.go
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
# The end-to-end tests borrow the admin panel's Prettier and TypeScript, with
# settings of their own.

# docker-compose.yml, with the server's .env.prod beside it.
COMPOSE := docker compose

# $(call each-app,command): run the command in every app, stopping at the
# first that fails.
each-app = for app in $(APPS); do echo "==> web/$$app"; (cd web/$$app && $(1)) || exit 1; done

.PHONY: help setup deps tidy dev start run build build-api build-web \
	fmt lint lint-go lint-web test test-go test-web test-integration bench vuln audit check check-examples ci \
	migrate-up migrate-down migrate-status migrate-new db-create db-reset db-psql \
	docker-up db-backup docker-down docker-logs docker-build docker-ps docker-config \
	clean

help: ## Show this help
	@awk -F ':.*## ' '/^## / {printf "\n\033[1m%s\033[0m\n", substr($$0, 4)} /^[a-z -]+:.*## / {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

## Setup

setup: ## Prepare a fresh checkout: .env.local, the database, dependencies
	@scripts/setup.sh

deps: ## Install the Go modules and the apps' packages
	go mod download
	@$(call each-app,bun install --frozen-lockfile)

tidy: ## Tidy go.mod and go.sum
	go mod tidy

## Run

dev: ## Start the API and the apps with hot reload, as .env.local says — http://localhost:5173, :5174, docs :5175
	@scripts/start.sh dev

start: ## Start the API and the apps from production builds — `make start env=dev` for hot reload
	@scripts/start.sh $(or $(env),prod)

run: ## Start only the API — :8080
	go run ./cmd/id

## Build

build: build-api build-web ## Build the API and both apps

build-api: ## Build the API into bin/id
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o bin/id ./cmd/id

build-web: ## Build both apps into web/*/build (run each with `node build`)
	@$(call each-app,bun install --frozen-lockfile && bun run build)

clean: ## Remove build output and logs
	rm -rf bin .logs $(foreach app,$(APPS),web/$(app)/build web/$(app)/.svelte-kit)

## Quality

fmt: ## Format every Go and app file in place
	gofmt -w $(GO_DIRS)
	@$(call each-app,bun run format)

lint: lint-go lint-web ## Check formatting, vet, staticcheck, lint and type-check, changing nothing

lint-go: ## Lint the Go code only
	@unformatted="$$(gofmt -l $(GO_DIRS))"; [[ -z $$unformatted ]] || { echo "not formatted (make fmt):"; echo "$$unformatted"; exit 1; }
	go vet $(PKGS)
	go tool staticcheck $(PKGS)

lint-web: ## Lint and type-check both apps: Prettier, ESLint, Stylelint, svelte-check
	@$(call each-app,bun run lint && bun run check)

test: test-go test-web ## Run the Go and app unit tests

test-go: ## Run the Go unit tests only
	go test $(PKGS)

test-web: ## Run the apps' unit tests only
	@$(call each-app,bun run test)

test-integration: ## Run the TestLive… tests against Postgres and Redis (throwaway databases)
	@. scripts/lib.sh && load_env && \
		dsn="$${ID_TEST_DB_DSN:-$${DB_URL:-$$ID_DB_DSN}}" && \
		{ [[ -n "$$dsn" ]] || { echo "test-integration: no database to test against: set ID_DB_DSN in .env.local, or ID_TEST_DB_DSN" >&2; exit 1; }; } && \
		ID_TEST_DB_DSN="$$dsn" \
		ID_TEST_REDIS="$${ID_TEST_REDIS:-$${ID_REDIS_HOST:+$$ID_REDIS_HOST:$${ID_REDIS_PORT:-6379}}}" \
		go test -count=1 -parallel 8 -run Live ./internal/... ./tests/...

check-examples: ## Build and type-check examples/ (Go, Spring Boot, SvelteKit, Expo, Flutter); downloads their dependencies
	@echo "==> examples/go-app"
	@cd examples/go-app && test -z "$$(gofmt -l .)" && go vet ./... && go build -o /dev/null .
	@echo "==> examples/spring-app"
	@cd examples/spring-app && ./mvnw -q -B compile
	@echo "==> examples/sveltekit-app"
	@cd examples/sveltekit-app && npm ci --silent && npx svelte-kit sync && npx svelte-check --tsconfig ./tsconfig.json --threshold warning
	@echo "==> examples/expo-app"
	@cd examples/expo-app && npm ci --silent && npx tsc --noEmit
	@echo "==> examples/flutter_app"
	@if command -v flutter >/dev/null; then cd examples/flutter_app && flutter pub get >/dev/null && flutter analyze lib; \
		else echo "    skipped: flutter is not installed"; fi
	@bash -n examples/register.sh && bash -n examples/check.sh

bench: ## Run the Go benchmarks
	go test -run '^$$' -bench . -benchmem $(PKGS)

# GO-2026-6909: crewjam/saml mishandles an assertion without its Issuer and
# a NameID outside SAML's namespace, and no release fixes it. Both need the
# provider's signature, and checkSAMLAssertions (internal/federation/sso_saml.go)
# refuses them before the library parses. Drop it when a release does.
VULN_IGNORE := GO-2026-6909

vuln: ## Report known vulnerabilities the Go code calls; fails on any not in VULN_IGNORE
	@VULN_IGNORE="$(VULN_IGNORE)" scripts/vuln.sh $(PKGS)

# Each advisory ignored is in build and lint tooling only, never in a built
# app (neither app's build output holds it), and matches only globs we write:
# - GHSA-g3hv-75wg-m249, minimatch: its fix (11.0.1) is outside the ^10 that
#   eslint and typescript-eslint ask for. Drop it when they move to 11.
# - GHSA-fc5q-39xc-vjpf, picomatch (vite, vitest, svelte-check, eslint): no
#   release fixes it (4.0.7 is the last). Drop it when one does.
AUDIT_IGNORE := --ignore=GHSA-g3hv-75wg-m249 --ignore=GHSA-fc5q-39xc-vjpf

audit: ## Report known vulnerabilities in both apps' packages (bun audit)
	@$(call each-app,bun audit $(AUDIT_IGNORE))

check: lint test ## Lint and unit-test everything: the check before a change is done

ci: check test-integration docker-config vuln audit ## Everything a CI run would do

## Database

migrate-up: ## Apply pending migrations
	go run ./cmd/id migrate up

migrate-down: ## Roll back the newest migration
	go run ./cmd/id migrate down

migrate-status: ## Show which migrations have run
	go run ./cmd/id migrate status

migrate-new: ## Create a migration — make migrate-new name=add_x
	@[[ -n "$(name)" ]] || { echo "usage: make migrate-new name=add_x"; exit 1; }
	go run ./cmd/id migrate new $(name)

db-create: ## Create the database in .env.local (else .env.prod) if it is missing
	@scripts/db.sh create

db-reset: ## Take every migration down and up again: a new installation (asks first)
	@scripts/db.sh reset

db-psql: ## Open psql on the database in .env.local (else .env.prod)
	@scripts/db.sh psql

## Docker (the server: docker-compose.yml, with .env.prod; DEPLOY.md)

docker-up: ## Build and start the API and the apps in the background, in production
	VERSION=$(VERSION) $(COMPOSE) build --pull
	VERSION=$(VERSION) $(COMPOSE) up -d --wait

db-backup: ## Dump the database in .env.prod (or .env.local) into backups/, keeping the newest 14 (KEEP=n)
	@scripts/db-backup.sh

docker-down: ## Stop the containers
	$(COMPOSE) down

docker-logs: ## Follow the logs — every service, or one: make docker-logs service=id-server
	$(COMPOSE) logs -f $(service)

docker-build: ## Build the images
	VERSION=$(VERSION) $(COMPOSE) build

docker-ps: ## Show the containers, their health and their ports
	@$(COMPOSE) ps --format 'table {{.Name}}\t{{.Status}}\t{{.Ports}}'

docker-config: ## Validate the stack, with .env.example for .env.prod (the include is internal/http's test)
	@docker compose -f docker-compose.stack.yml --env-file .env.example config -q --no-env-resolution && echo "docker-compose.stack.yml is valid"
