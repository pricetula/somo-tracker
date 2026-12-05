# Somotracker

School management system — email OTP authentication, org/school onboarding, and dashboard.

## Workspace

| Directory | Description |
|-----------|-------------|
| `frontend/` | TanStack Start + Tailwind + shadcn/ui (Next.js BFF proxy → Go backend) |
| `backend/` | Go Fiber v3 API + worker, PostgreSQL, Redis, Asynq |
| `marketing/` | Marketing site (Astro) |
| `docs/` | Architecture docs, runbooks, specs, ADRs |

## Tech Stack

- **Backend:** Go 1.23+, Fiber v3, PostgreSQL 18, Redis 7, Asynq, goose migrations, sqlc
- **Frontend:** TypeScript, TanStack Start, Tailwind CSS, shadcn/ui, Vitest
- **Marketing:** Astro
- **Secrets:** Doppler (runtime injection — no `.env` committed)
- **CI:** GitHub Actions (unit tests on push/PR to `main`)
- **Deploy:** Frontend → Vercel (`app.somotracker.com`), Backend → Render (`api.somotracker.com`)

## Local Development

### Prerequisites

- **Go** (see `backend/go.mod`)
- **Node.js** + **pnpm** (see `frontend/package.json`)
- **Docker** (PostgreSQL 18 + Redis 7 — managed externally per AGENTS.md rule #1)
- **Doppler** (all configuration injected at runtime)

### Step 1: Infrastructure

Start PostgreSQL and Redis via Docker Compose (run this yourself, not via the agent):

```bash
docker compose up -d postgres redis
```

Verify they are healthy:
- PostgreSQL: `pg_isready -U somotracker -d somotracker` on port 5432
- Redis: `redis-cli ping` on port 6379

### Step 2: Secrets (Doppler)

All configuration is injected by Doppler at runtime. No `.env` values are committed.

Run with Doppler:

```bash
doppler run -- make dev
```

Required backend variables (see `docs/secrets.md` for full reference):
- `DATABASE_URL`, `REDIS_URL`, `BREVO_API_KEY`, `EMAIL_HMAC_KEY`, `SESSION_COOKIE_NAME`, `CORS_ORIGINS`, `APP_ENV`, `PORT`, `LOG_LEVEL`
- `BODY_LIMIT_MB`, `READ_TIMEOUT_SECONDS`, `WRITE_TIMEOUT_SECONDS`, `IDLE_TIMEOUT_SECONDS`, `DEFAULT_PAGE_SIZE`, `MAX_PAGE_SIZE`, `MAX_BATCH_SIZE`
- `TURNSTILE_SECRET_KEY`, `TURNSTILE_ENABLED` (if Turnstile is on)

Required frontend variables:
- `API_URL`, `APP_URL`, `SESSION_COOKIE_NAME`, `APP_ENV`, `NODE_ENV`, `PORT`, `HOSTNAME`
- `TURNSTILE_SITE_KEY` (if Turnstile is on)

### Step 3: Run the dev stack

Full stack with HMR (frontend Vite, backend Air):

```bash
doppler run -- make dev
```

Or local dev — DBs in Docker, backend/frontend run natively:

```bash
docker compose up -d postgres redis
cd backend && air -c .air.toml &   # backend on :3030
cd frontend && pnpm dev &          # frontend on :3000
```

Open `http://localhost:3000/login` to test the OTP flow.

### Step 4: Run tests

```bash
# Backend unit tests
cd backend && go test ./...

# Backend vet + lint
cd backend && go vet ./...
cd backend && golangci-lint run ./...

# Frontend typecheck + lint
cd frontend && pnpm typecheck
cd frontend && pnpm lint

# All tests (short)
make test-short

# Integration tests (local only, requires Docker)
cd backend && go test -tags=integration ./...
cd backend && go test -tags=integration -v -run TestStartup ./internal/app/
```

See `docs/local-dev.md` for the full runbook including troubleshooting.

## Commands

| Command | Description |
|---------|-------------|
| `make dev` | Start full dev stack (Docker Compose + HMR) |
| `make dev-local` | DBs in Docker, backend/frontend run natively |
| `make dev-stop` | Stop dev stack |
| `make test` | Run all tests (backend + frontend + marketing) |
| `make test-backend` | Run backend tests |
| `make test-integration` | Run backend integration tests |
| `make lint` | Run linters (backend + frontend + marketing) |
| `make vet` | Run `go vet` |
| `make fmt` | Format code |
| `make typecheck` | Run TypeScript typecheck (frontend) |
| `make generate` | Generate sqlc, swagger, frontend API types |
| `make generate-swag` | Regenerate Swagger docs |
| `make generate-frontend-types` | Regenerate frontend API types |
| `make docker-up` | Start docker stack (detached) |
| `make docker-down` | Stop docker stack (with volumes) |
| `make db-migrate-up` | Run goose migrations up |
| `make db-seed` | Seed development data |

See the [Makefile](Makefile) for the full list.

## Deployment

| Service | URL | Provider | Source |
|---------|-----|----------|--------|
| Frontend | `https://app.somotracker.com` | Vercel | `frontend/` on `main` |
| Backend | `https://api.somotracker.com` | Render | `backend/` on `main` |

### How changes deploy

1. Create a feature branch from `develop`
2. Open a PR against `develop`
3. Merge to `develop`
4. Release PR: `develop` → `main`
5. Push to `main` triggers:
   - Vercel auto-deploys frontend
   - Render auto-deploys backend
   - GitHub CI runs unit tests

See `docs/deployment.md` for full deployment details.

## Security

Somotracker uses **email-based OTP** authentication with optional **Cloudflare Turnstile** bot protection:

- OTP codes are HMAC-signed, never stored plaintext
- Session tokens are SHA-256 hashed before storage
- Session cookies are `HttpOnly`, `SameSite=Lax`, `Secure` in production
- Rate limiting per IP and per email (Redis atomic counters)
- Account enumeration protection (generic responses)
- Turnstile verified server-side only; fail closed on upstream failure

See `docs/security.md` and `docs/auth-flow.md` for details.

## Contributing

### Git workflow

- **No direct pushes to `main` or `develop`** — create a feature branch from `develop`, then open a PR against `develop`
- **Conventional commits**: `feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`, etc.
  - Example: `feat: add Cloudflare Turnstile protection to OTP request flow`
- **Small, well-documented PRs** — one logical change per commit

### Pre-push compliance

A lefthook pre-push hook runs `go vet`, `golangci-lint`, ESLint, `tsc`, and `go test -short`. All must pass before pushing.

### Generated API types

Frontend API types are generated from the backend OpenAPI spec (`backend/docs/swagger.json`) and must never be hand-edited:

1. Add swagger annotations (`@Router`, `@Summary`, `@Param`, `@Success`, etc.) to new/changed backend handlers
2. `make generate-swag` → regenerate `backend/docs/swagger.json` and `swagger.yaml`
3. `make generate-frontend-types` → regenerate `frontend/src/lib/generated/api.ts`
4. Commit generated files before pushing (`make generate-check` fails on uncommitted changes)

### Secrets

- Never commit real secret values to `.env` (gitignored) or any tracked file
- Secrets are injected by Doppler at runtime
- Required values (`DATABASE_URL`, `BREVO_API_KEY`, `EMAIL_HMAC_KEY`, `SESSION_COOKIE_NAME`) are validated at startup in `config.validate()`

### Test before committing

```bash
cd backend && go test ./...
cd frontend && pnpm typecheck
```

## Database Version Standard

**PostgreSQL 18** is the standard everywhere: `docker-compose.yml`, integration tests, and any local dev DB.

Integration tests use `postgres:18` via testcontainers, matching `docker-compose.yml`.

## Documentation

- `docs/local-dev.md` — Local development runbook
- `docs/secrets.md` — Backend & frontend secrets reference
- `docs/deployment.md` — Deployment overview
- `docs/security.md` — Security overview
- `docs/auth-flow.md` — Authentication flow (signup, signin, onboarding)
- `docs/bff-proxy.md` — BFF / proxy architecture
- `docs/reviews/backend-implementation-review.md` — Backend implementation, security, and production-readiness review
- `docs/adr/` — Architecture decision records
- `docs/specs/` — Feature specifications

## License

Private — Somotracker