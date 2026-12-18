# Development shortcuts for the gittuf metadata visualizer.
# Run `make` or `make help` to list the available targets.
#
# The commands below intentionally mirror .github/workflows/frontend.yml and
# go-backend.yml so local runs match CI.

NPM     ?= npm
GO      ?= go
COMPOSE ?= docker compose

.DEFAULT_GOAL := help

.PHONY: help setup setup-frontend setup-backend dev-frontend dev-backend \
        build build-frontend build-backend test test-backend \
        lint lint-backend lint-frontend docker-build docker-up clean

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

setup: setup-frontend setup-backend ## Install frontend and backend dependencies

setup-frontend: ## Install frontend dependencies (same flags as CI)
	cd frontend && $(NPM) ci --legacy-peer-deps

setup-backend: ## Download Go module dependencies
	cd go-backend && $(GO) mod download

dev-frontend: ## Start the Next.js dev server on http://localhost:3000
	cd frontend && $(NPM) run dev

dev-backend: go-backend/.env ## Start the Go backend on http://localhost:8080
	cd go-backend && $(GO) run cmd/server/main.go

# The backend calls godotenv.Load() and exits if go-backend/.env is missing,
# so create an empty one on demand. It is gitignored; add PORT=<port> to it
# to override the default 8080.
go-backend/.env:
	@echo "# Created by 'make dev-backend' (the backend requires a .env to start)." > $@
	@echo "# Add PORT=<port> here to override the default port 8080." >> $@

build: build-frontend build-backend ## Build frontend and backend

build-frontend: ## Build the Next.js production bundle
	cd frontend && $(NPM) run build

build-backend: ## Build the Go server binary to go-backend/build/server
	cd go-backend && $(GO) build -o build/server ./cmd/server/main.go

test: test-backend ## Run all tests (frontend has no test script yet)

test-backend: ## Run Go tests
	cd go-backend && $(GO) test ./...

lint: lint-backend lint-frontend ## Lint backend and frontend

lint-backend: ## Run golangci-lint (requires golangci-lint on PATH)
	cd go-backend && golangci-lint run

lint-frontend: ## Run ESLint via the frontend package script
	cd frontend && $(NPM) run lint

docker-build: ## Build the Docker Compose frontend image (compose.yaml)
	$(COMPOSE) build

docker-up: ## Start the frontend via Docker Compose (backend not included)
	$(COMPOSE) up --build

clean: ## Remove build artifacts
	rm -rf frontend/.next go-backend/build
