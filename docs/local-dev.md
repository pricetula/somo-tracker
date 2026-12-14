# Local Development Runbook

## Prerequisites

- **Go** (see `backend/go.mod`)
- **Node.js** + **pnpm** (see `frontend/package.json`)
- **Docker** (for PostgreSQL + Redis — managed externally, do not run `docker compose` from the agent)
- **Doppler** (for secrets injection)

> **Rule**: The agent must not run Docker commands. Docker is managed separately. The agent only writes code, runs tests, and analyzes files.

## Step 1: Infrastructure

Start PostgreSQL 18 and Redis 7 via Docker Compose (managed externally):

```bash
# From repo root — run this yourself, not via the agent
docker compose up -d postgres redis
```

Verify they are healthy:
- PostgreSQL: `pg_isready -U somotracker -d somotracker` on port 5432
- Redis: `redis-cli ping` on port 6379

## Step 2: Secrets (Doppler)

All configuration is injected by Doppler at runtime. No `.env` values are committed.

Required backend variables:
```
DATABASE_URL=postgres://somotracker:somotracker@localhost:5432/somotracker?sslmode=disable
REDIS_URL=redis://localhost:6379
BREVO_API_KEY=<from Doppler>
EMAIL_HMAC_KEY=<32-byte secret from Doppler>
SESSION_COOKIE_NAME=session
BFF_SERVICE_SECRET=<32-byte secret from Doppler>
TURNSTILE_SECRET_KEY=<from Doppler>
TURNSTILE_EXPECTED_HOST=localhost:3000
CORS_ORIGINS=http://localhost:3000
APP_ENV=development
PORT=3030
BODY_LIMIT_MB=1
READ_TIMEOUT_SECONDS=30
WRITE_TIMEOUT_SECONDS=30
IDLE_TIMEOUT_SECONDS=120
DEFAULT_PAGE_SIZE=20
MAX_PAGE_SIZE=100
MAX_BATCH_SIZE=100
```

Required frontend variables:
```
API_URL=http://localhost:3030
APP_URL=http://localhost:3000
SESSION_COOKIE_NAME=session
BFF_SERVICE_SECRET=<same value as the backend>
APP_ENV=development
NODE_ENV=development
PORT=3000
HOSTNAME=0.0.0.0
```

## Step 3: Run Backend

```bash
cd backend
go mod download
go test ./...           # run unit tests
go run ./cmd/api        # start API server
```

Backend listens on port 3030 (or `$PORT`).

## Step 4: Run Frontend

```bash
cd frontend
pnpm install
pnpm typecheck          # verify types
pnpm dev                # start Next.js dev server
```

Frontend listens on port 3000 (or `$PORT`).

Open `http://localhost:3000/login` to test the OTP flow.

## Step 5: Run Tests

```bash
# Backend unit tests
cd backend && go test ./...

# Backend vet + lint
cd backend && go vet ./...
cd backend && golangci-lint run ./...

# Frontend typecheck
cd frontend && pnpm typecheck

# Frontend lint
cd frontend && pnpm lint

# Frontend tests
cd frontend && pnpm test
```

## Step 6: Integration Tests (Local Only)

Integration tests use testcontainers (requires Docker). Run locally only — not in CI:

```bash
cd backend && go test -tags=integration ./...
```

Startup integration test:
```bash
cd backend && go test -tags=integration -v -run TestStartup ./internal/app/
```

## Step 7: Verify End-to-End Auth Flow

### Scenario A: New User (Signup → Onboarding → Dashboard)

1. Open `http://localhost:3000/login`
2. Enter a new email (not previously registered) → Turnstile widget appears → click "Send code"
3. Check backend logs: `POST /api/v1/auth/otp/request` received
4. Check the `email_outbox` table for a `pending` record (email is delivered asynchronously via Brevo)
5. Enter the 6-digit code from the email → click "Verify"
6. Frontend redirects to `/onboarding` (new user → `needs_onboarding=true`)
7. Fill the onboarding form:
   - Organization name: `Acme School District`
   - School name: `Lincoln High School`
   - Your name: `Jane Doe`
   - Country: select from dropdown
   - Education system: select from dropdown
8. Click "Create organization & school"
9. Frontend redirects to `/dashboard` (temporary session upgraded to full)
10. Verify in database:
    - `organizations.name = 'Acme School District'`, `onboarding_completed_at` is set
    - `users.name = 'Jane Doe'`
    - `schools.name = 'Lincoln High School'` under the new organization
    - `user_schools` row: user → school, role=`owner`
    - `sessions` row: `session_type = 'full'`, `active_school_id` = new school

### Scenario B: Existing User (Signin → Dashboard)

1. Open `http://localhost:3000/login`
2. Enter the email from Scenario A (now registered) → click "Send code"
3. Enter the 6-digit code → click "Verify"
4. Frontend redirects directly to `/dashboard` (existing user → `needs_onboarding=false`, no onboarding needed)
5. Verify in database:
    - `sessions` row: `session_type = 'full'`, `active_school_id` set (if user has one school)

### Scenario C: Verify Cookies

After successful OTP verify (Scenario A, before onboarding):

| Cookie | Value | Purpose |
|--------|-------|---------|
| `session` | `<opaque-token>` | Temporary session, HttpOnly |
| `needs_onboarding` | `"true"` | Flag for proxy to route to `/onboarding` |

After successful onboarding (Scenario A, step 9):

| Cookie | Value | Purpose |
|--------|-------|---------|
| `session` | `<new-opaque-token>` | Full session (rotated token), HttpOnly |
| `needs_onboarding` | *(cleared, MaxAge=-1)* | Onboarding complete |

### Scenario D: Returning User (Session Restore)

1. Close the browser tab
2. Reopen `http://localhost:3000/` (or any protected route)
3. Proxy middleware reads `session` cookie → allows access (no backend call)
4. If `needs_onboarding=true` → redirects to `/onboarding`
5. If `needs_onboarding=false` → allows access to dashboard

## Troubleshooting

| Issue | Likely Cause | Fix |
|-------|-------------|-----|
| `connect redis: connection refused` | `REDIS_URL` empty or wrong host | Set `REDIS_URL=redis://localhost:6379` |
| `missing required environment variables` | Doppler not injecting a required var | Add var to Doppler, restart |
| `invalid configuration` | Missing `TURNSTILE_SECRET_KEY`, `SESSION_COOKIE_NAME`, etc. | Add to Doppler config |
| CORS error in browser | `CORS_ORIGINS` doesn't include frontend origin | Set `CORS_ORIGINS=http://localhost:3000` |
| Turnstile widget not loading | Site key mismatch or ad blocker | Check `0x4AAAAAAGHleNH8xjjhEUQL` is hard-coded |
| 403 on OTP request | Turnstile token missing or verification failed | Ensure token is sent; check `TURNSTILE_SECRET_KEY` matches site key |

## Database

Migrations are managed by goose under `backend/migrations/`. They run automatically on backend startup via `app.New()`.

Global/reference seed data (`countries`, `education_systems`, `education_levels`, `grading_scales`, `grading_bands`, `subjects`, `topics`, `sub_topics`) is seeded automatically on every backend startup after migrations. It is idempotent and safe to re-run.

```bash
# Manual seeding (optional, runs automatically on startup)
cd backend && go run ./cmd/seed
# or
make db-seed
```

```bash
# Check migration status (manual, not via agent)
cd backend && goose postgres "$DATABASE_URL" status
```

## Ports

| Service | Port | Notes |
|---------|------|-------|
| PostgreSQL | 5432 | Via Docker |
| Redis | 6379 | Via Docker |
| Go Backend | 3030 | `$PORT` |
| Next.js Frontend | 3000 | `$PORT` |
