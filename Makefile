# Thin wrappers around Docker: nothing needs to be installed on the host
# except Docker itself (with the Compose plugin).

COMPOSE := docker compose
UID_GID := $(shell id -u):$(shell id -g)
GO_IMAGE   := golang:1.26-alpine
NODE_IMAGE := node:24-alpine

.PHONY: help init up down logs ps test lint psql build-prod clean

help: ## Show this help
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-12s %s\n", $$1, $$2}'

init: ## One-off bootstrap: create .env and resolve Go/Node dependencies in containers
	@test -f .env || cp .env.example .env
	docker run --rm --user $(UID_GID) -e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOPATH=/tmp/gopath \
		-v $(CURDIR)/backend:/app -w /app $(GO_IMAGE) go mod tidy
	docker run --rm --user $(UID_GID) -e HOME=/tmp \
		-v $(CURDIR)/frontend:/app -w /app $(NODE_IMAGE) npm install --package-lock-only

up: ## Start the dev stack (hot reload) in the background
	@test -f .env || cp .env.example .env
	$(COMPOSE) up -d --build

down: ## Stop the dev stack (data is kept)
	$(COMPOSE) down

logs: ## Follow logs of all services
	$(COMPOSE) logs -f

ps: ## Show service status
	$(COMPOSE) ps

test: ## Run backend tests and frontend type-check in containers
	$(COMPOSE) run --rm --no-deps backend go test ./...
	$(COMPOSE) run --rm --no-deps frontend npm run typecheck

lint: ## Run go vet
	$(COMPOSE) run --rm --no-deps backend go vet ./...

psql: ## Open a psql shell in the database container
	$(COMPOSE) exec db sh -c 'psql -U "$$POSTGRES_USER" "$$POSTGRES_DB"'

build-prod: ## Build the production images
	docker build --target prod -t tutorials-backend:local ./backend
	docker build --target prod -t tutorials-frontend:local ./frontend

clean: ## Stop the stack and DELETE all volumes (database included)
	$(COMPOSE) down -v
