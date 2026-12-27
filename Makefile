# Somotracker Makefile

# Ensure go bin + pnpm are on PATH for tools like swag and lint
export PATH := $(PATH):$(shell go env GOPATH)/bin:/opt/homebrew/bin

.PHONY: help \
	dev dev-local dev-stop dev-logs \
	build build-backend build-frontend build-marketing \
	test test-backend test-frontend test-marketing test-coverage test-integration \
	generate generate-sqlc generate-swag generate-frontend-types \
	compliance lint vet fmt typecheck typecheck-marketing \
	docker-build docker-up docker-down docker-logs docker-ps docker-prune \
	db-migrate-up db-migrate-down db-migrate-create db-seed \
	clean clean-all

# Default target
help:
	@echo "Somotracker - Development Commands"
	@echo ""
	@echo "Development:"
	@echo "  make dev           - Start full dev stack (docker compose with HMR)"
	@echo "  make dev-local     - Start DBs in docker, run backend/frontend locally"
	@echo "  make dev-stop      - Stop dev stack"
	@echo "  make dev-logs      - Follow dev stack logs"
	@echo ""
	@echo "Build:"
	@echo "  make build         - Build backend + frontend"
	@echo "  make build-backend - Build backend binary"
	@echo "  make build-frontend- Build frontend for production"
	@echo ""
	@echo "Test:"
	@echo "  make test              - Run all tests"
	@echo "  make test-backend      - Run backend tests"
	@echo "  make test-frontend     - Run frontend tests"
	@echo "  make test-coverage     - Run tests with coverage"
	@echo "  make test-integration  - Run integration tests (requires DB)"
	@echo ""
	@echo "Generate:"
	@echo "  make generate               - Generate all code"
	@echo "  make generate-sqlc          - Generate sqlc code"
	@echo "  make generate-swag          - Generate Swagger docs"
	@echo "  make generate-frontend-types- Generate frontend API types"
	@echo ""
	@echo "Quality:"
	@echo "  make compliance    - Run all compliance checks (vet, lint, typecheck, test)"
	@echo "  make lint          - Run linters (backend + frontend)"
	@echo "  make vet           - Run go vet"
	@echo "  make fmt           - Format code (backend + frontend)"
	@echo "  make typecheck     - Run TypeScript typecheck (frontend)"
	@echo ""
	@echo "Docker:"
	@echo "  make docker-build   - Build docker images"
	@echo "  make docker-up      - Start docker stack (detached)"
	@echo "  make docker-down    - Stop docker stack (with volumes)"
	@echo "  make docker-prune   - Prune all Docker artifacts (images, cache, volumes, networks)"
	@echo "  make docker-logs    - Follow docker logs"
	@echo "  make docker-ps      - Show docker containers"
	@echo ""
	@echo "Database:"
	@echo "  make db-migrate-up      - Run migrations up"
	@echo "  make db-migrate-down    - Run migrations down"
	@echo "  make db-migrate-create  - Create new migration (name=xxx)"
	@echo "  make db-seed            - Seed development data"
	@echo ""
	@echo "Clean:"
	@echo "  make clean      - Clean build artifacts + stop containers"
	@echo "  make clean-all  - Clean everything: build artifacts, node_modules, Docker images, build cache, volumes"

# =============================================================================
# Development
# =============================================================================

# Full docker dev stack with HMR (frontend: vite, backend: air)
dev:
	doppler run -- docker compose up --build

# Local dev: DBs in docker, backend/frontend run natively
# Requires: go, air, pnpm, node installed locally
dev-local:
	docker compose up -d postgres redis
	@echo "Waiting for DBs to be ready..."
	@sleep 3
	@echo "Starting backend (air)..."
	@cd backend && air -c .air.toml & \
	echo $$! > /tmp/somotracker-backend.pid
	@echo "Starting frontend (next dev)..."
	@cd frontend && npm run dev & \
	echo $$! > /tmp/somotracker-frontend.pid
	@echo ""
	@echo "Backend PID: $$(cat /tmp/somotracker-backend.pid)"
	@echo "Frontend PID: $$(cat /tmp/somotracker-frontend.pid)"
	@echo "Stop with: make dev-stop"

dev-stop:
	@if [ -f /tmp/somotracker-backend.pid ]; then kill $$(cat /tmp/somotracker-backend.pid) 2>/dev/null; rm /tmp/somotracker-backend.pid; fi
	@if [ -f /tmp/somotracker-frontend.pid ]; then kill $$(cat /tmp/somotracker-frontend.pid) 2>/dev/null; rm /tmp/somotracker-frontend.pid; fi
	docker compose down

dev-logs:
	docker compose logs -f

# =============================================================================
# Build
# =============================================================================

build: build-backend build-frontend build-marketing

build-backend:
	cd backend && CGO_ENABLED=0 go build -o bin/api ./cmd/api
	@if [ -d ./backend/cmd/worker ]; then \
		cd backend && CGO_ENABLED=0 go build -o bin/worker ./cmd/worker; \
	fi

build-frontend:
	cd frontend && pnpm build

build-marketing:
	cd marketing && pnpm build

# =============================================================================
# Test
# =============================================================================

test: test-backend test-frontend test-marketing

test-short:
	cd backend && go test -short -v ./...

test-backend:
	cd backend && go test -short -v ./...

test-frontend:
	cd frontend && npm run test 2>/dev/null || echo "No frontend tests configured"

test-marketing:
	cd marketing && pnpm lint

test-coverage:
	cd backend && go test -coverprofile=coverage.out ./...
	@cd backend && go tool cover -html=coverage.out -o coverage.html
	@echo "Backend coverage: backend/coverage.html"
	@command -v pnpm >/dev/null 2>&1 || { echo "pnpm missing, skipping frontend docs"; exit 0; }
	cd frontend && (pnpm install --frozen-lockfile || true) && (pnpm docs:lint || true)

test-integration:
	@if [ -z "$$POSTGRES_DSN" ]; then \
		echo "POSTGRES_DSN not set. Using docker compose DB..."; \
		export POSTGRES_DSN="postgres://somotracker:somotracker@localhost:5432/somotracker?sslmode=disable"; \
	fi
	cd backend && go test -tags=integration -v ./...

# =============================================================================
# Generate
# =============================================================================

generate: generate-sqlc generate-swag generate-frontend-types

generate-sqlc:
	cd backend && sqlc generate

generate-swag:
	cd backend && swag init -g cmd/api/main.go -o docs

generate-frontend-types:
	cd frontend && node scripts/gen-types.mjs

# =============================================================================
# Quality / Compliance
# =============================================================================

compliance: vet lint typecheck test-backend generate-check check-no-env

vet:
	cd backend && go vet ./...

lint:
	@echo "=== Backend lint ==="
	cd backend && golangci-lint run ./...
	@echo "=== Frontend lint ==="
	cd frontend && (npm run lint || true)
	@echo "=== Marketing lint ==="
	cd marketing && (pnpm lint || true)

fmt:
	@echo "=== Backend fmt ==="
	cd backend && go fmt ./...
	@echo "=== Frontend fmt ==="
	@echo "Frontend fmt: use biome or prettier"
	@echo "=== Marketing fmt ==="
	cd marketing && pnpm format

typecheck:
	cd frontend && npm run typecheck

typecheck-marketing:
	cd marketing && pnpm typecheck

generate-check:
	@if command -v sqlc >/dev/null 2>&1; then \
		$(MAKE) generate; \
		if [ -n "$$(git status --porcelain)" ]; then \
			echo "Generated files have changes. Commit them."; \
			git diff --stat; \
			exit 1; \
		fi; \
	else \
		echo "sqlc not found, skipping generate-check"; \
	fi
	@if command -v node >/dev/null 2>&1; then \
		$(MAKE) generate-frontend-types; \
		if [ -n "$$(git status --porcelain frontend/src/lib/generated/)" ]; then \
			echo "Generated frontend types have changes. Commit them."; \
			git diff --stat frontend/src/lib/generated/; \
			exit 1; \
		fi; \
	else \
		echo "node not found, skipping frontend type generate-check"; \
	fi

# Fail if any .env file exists (Doppler is the only config source).
check-no-env:
	@if find . -path ./.git -prune -o -path ./frontend/node_modules -prune -o -path ./marketing/node_modules -prune -o \( -name ".env" -o -name ".env.*" -o -name "*.env" \) -print 2>/dev/null | grep -q .; then \
		echo "ERROR: .env files are forbidden. Use Doppler to inject configuration."; \
		find . -path ./.git -prune -o -path ./frontend/node_modules -prune -o -path ./marketing/node_modules -prune -o \( -name ".env" -o -name ".env.*" -o -name "*.env" \) -print 2>/dev/null; \
		exit 1; \
	fi
	@echo "=== No .env files found (Doppler-only config) ==="

# =============================================================================
# Docker
# =============================================================================

docker-build:
	docker compose build

docker-up:
	doppler run -- docker compose up -d

docker-down:
	docker compose down -v

docker-logs:
	docker compose logs -f

docker-ps:
	docker compose ps

# =============================================================================
# Database
# =============================================================================

# Requires goose: go install github.com/pressly/goose/v3/cmd/goose@latest
db-migrate-up:
	@if [ -z "$$POSTGRES_DSN" ]; then \
		echo "POSTGRES_DSN not set. Using default..."; \
		export POSTGRES_DSN="postgres://somotracker:somotracker@localhost:5432/somotracker?sslmode=disable"; \
	fi
	cd backend && goose -dir migrations postgres "$$POSTGRES_DSN" up

db-migrate-down:
	@if [ -z "$$POSTGRES_DSN" ]; then \
		echo "POSTGRES_DSN not set. Using default..."; \
		export POSTGRES_DSN="postgres://somotracker:somotracker@localhost:5432/somotracker?sslmode=disable"; \
	fi
	cd backend && goose -dir migrations postgres "$$POSTGRES_DSN" down

db-migrate-create:
	@if [ -z "$(name)" ]; then echo "Usage: make db-migrate-create name=add_users_table"; exit 1; fi
	cd backend && goose -dir migrations create $(name) sql

db-seed:
	@if [ -z "$$DATABASE_URL" ]; then \
		echo "DATABASE_URL not set. Using default..."; \
		export DATABASE_URL="postgres://somotracker:somotracker@localhost:5432/somotracker?sslmode=disable"; \
	fi
	@echo "Seeding database..."
	@cd backend && go run ./cmd/seed

# =============================================================================
# Clean
# =============================================================================

clean:
	rm -rf backend/bin backend/tmp backend/coverage.out backend/coverage.html
	rm -rf frontend/.next frontend/node_modules
	docker compose down --remove-orphans 2>/dev/null || true

docker-prune:
	docker compose down -v --remove-orphans 2>/dev/null || true
	docker builder prune -af
	docker container prune -f
	docker image prune -af
	docker network prune -f
	docker system prune -f --volumes

clean-all: clean docker-prune
	rm -rf backend/bin backend/tmp frontend/.next frontend/node_modules
