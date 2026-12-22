# Architecture Overview: How Somotracker Works

## Who this is for

New developers joining the project. This document explains the system's high-level architecture,
the request lifecycle, the layering rules, and where key code lives. It is an orientation guide,
not a contract. For normative behavior see `docs/specs/019-backend-production-contract.md` and
the accepted ADRs in `docs/adr/`.

ADRs capture *decisions* and specs capture *contracts*. This document describes the *running
system* as it exists today.

---

## 1. System diagram

```
Browser (Next.js frontend, port 3000)
        │  HTTP + cookies
        ▼
Next.js API routes / BFF  (frontend/src/app/api/)
        │  server-to-server HTTP (API_URL)
        ▼
Go backend API (port 3030)
  ┌─────────────────────────────────────────────┐
  │  Handler → Service → Store → sqlc queries   │
  └─────────────────────────────────────────────┘
        │  SQL                    │  Redis commands
        ▼                         ▼
  PostgreSQL 18              Redis 7
  (migrations + seed)        (rate limits, PoW, sessions)

Go backend also calls:
  • Brevo (email delivery, via transactional outbox)
  • Cloudflare Turnstile (bot verification, server-side)
```

- The browser never calls the Go API directly. All traffic goes through Next.js API routes
  under `frontend/src/app/api/`, which proxy to the Go backend.
- The Go backend sets `HttpOnly` session cookies on responses; Next.js forwards `Set-Cookie`
  headers to the browser.
- Secrets (`TURNSTILE_SECRET_KEY`, `BREVO_API_KEY`, `EMAIL_HMAC_KEY`, etc.) live only in the
  Go backend, injected by Doppler at runtime.

---

## 2. Backend layering: Handler → Service → Store → sqlc

Every backend domain (auth, education) follows the same three-layer boundary:

```
Handler (transport)
  └─ parses/validates input, calls service, writes HTTP response
Service (business logic + authorization)
  └─ owns transactions, rules, and domain state
Store (data access)
  └─ wraps sqlc-generated queries + any raw SQL
sqlc-generated queries (backend/internal/*/store/gen/)
  └─ type-safe SQL queries against PostgreSQL
```

### Rules

- **Handlers never call stores directly.** They call service methods only.
- **No raw SQL in handlers.** Handlers import neither `pgxpool` nor sqlc directly.
- **Services own transactions.** If an operation touches multiple tables, the service wraps it
  in one transaction.
- **No public `Store()` accessors.** The previous violation (BACKEND-015) was fixed by removing
  them.

### Example: auth domain

```
backend/internal/auth/
  handler/handler.go     # HTTP: parse body, validate, call svc, write JSON
  service/service.go     # Business logic: OTP HMAC, session creation, transactions
  store/store.go         # Store interface + sqlc query wrapping
  store/gen/             # sqlc-generated query code (do not hand-edit)
```

---

## 3. Request lifecycle: OTP request (concrete example)

`POST /api/v1/auth/otp/request` — "send me a 6-digit code"

1. **Browser → Next.js BFF** — `POST /api/auth/otp/request` with `{ email, turnstile_token }`.
2. **BFF → Go backend** — forwards to `POST /api/v1/auth/otp/request`, including `X-BFF-Service-Secret`
   and the client IP (`X-Client-IP`).
3. **Go middleware chain** (order matters):
   1. Request ID assigned (correlation for tracing/error responses).
   2. Prometheus metrics middleware starts recording.
   3. Exempt paths (`/livez`, `/healthz`, `/readyz`, `/metrics`) pass through.
   4. `BFF_SERVICE_SECRET` verified — blocks direct public-URL access to the Go API.
   5. Trusted BFF CIDR check (optional).
   6. Client IP extracted/normalized from `X-Client-IP`.
   7. Session resolution — attaches `userID` to context if a session cookie exists.
   8. Global rate limit — keys on `userID` when authenticated, else IP.
4. **Handler** (`RequestOTP`):
   - Validates body (JSON, email format, Turnstile token present).
   - Normalizes email via `email.NormalizeEmail`.
   - Verifies Turnstile (server-side only). Upstream failure → 502; bad token → 403.
   - Applies request-abuse counters (separate from provider-send budget).
5. **Service** (`service.RequestOTP`):
   - In one DB transaction: invalidates prior active challenges for the email, creates a new
     `login_challenge` (with `code_mac = HMAC(EMAIL_HMAC_KEY, challenge_id || code)` — never
     plaintext), and creates an encrypted `email_outbox` row.
   - Does **not** launch an untracked fire-and-forget Brevo goroutine.
6. **Outbox worker** (in-process, started in `App.Start`):
   - Claims pending `email_outbox` rows with `FOR UPDATE SKIP LOCKED`, delivers via Brevo,
   - Records attempts, exponential backoff, terminal failure, provider message ID, `sent_at`.
7. **Go → BFF → Browser** — returns `{ ok, message, challenge_id }` (same whether or not the
   account exists — enumeration resistant). Browser stores `challenge_id`, switches to "verify"
   step.

OTP verify (`POST /api/v1/auth/otp/verify`) follows a similar path: claim the challenge
atomically (one concurrent claimer max), constant-time HMAC compare, increment `attempt_count`
on failure, create a session (temporary 30 min for new users, full 30 days for existing), set
`HttpOnly` cookie.

---

## 4. Configuration & secrets

- **Doppler injects all configuration at runtime.** No `.env` values are committed; `.env` is
  gitignored.
- **No fallback defaults in `config.go`** — every value comes from the environment via
  `firstNonEmpty("YOUR_VAR")` with no default string.
- `config.validate()` runs at startup and fails fast if any required value is missing or invalid
  (`DATABASE_URL`, `BREVO_API_KEY`, `EMAIL_HMAC_KEY`, `SESSION_COOKIE_NAME`, rate limits, timeouts,
  page sizes, secret min lengths, `APP_ENV` enum, etc.).
- The validated `Config` object is passed into components; nothing re-reads environment variables
  at request time.

See `docs/secrets.md` for the full env var reference and `AGENTS.md` for the config contract.

---

## 5. Database, migrations, and seeding

- **PostgreSQL 18** is the standard everywhere (docker-compose, integration tests, local dev).
- Migrations are managed by **goose** under `backend/migrations/`, e.g.
  `00000000000013_tenant_isolation.sql`.
- Migrations run automatically on backend startup via `app.New()` before the server starts.
- Global/reference seed data (`countries`, `education_systems`, `education_levels`,
  `grading_scales`, `grading_bands`, `subjects`, `topics`, `sub_topics`) is seeded idempotently
  on every startup via `seed.Run`. Safe to re-run.
- Per-school config is seeded via `SeedSchoolConfig`, also idempotent.
- Migrations and seed assets are embedded/included in the production artifact; the API does not
  depend on a working directory or untracked runtime files.

---

## 6. Rate limiting & bot defense

- Each tier and identifier uses an **independent Redis key** (e.g.
  `rl:otp_request:ip:{ip}`, `rl:otp_request:send_budget:global`). Global traffic never consumes
  an endpoint-specific allowance.
- Redis keys contain no raw email or PII; email identifiers use `HMAC-SHA256`.
- Atomic Redis Lua sliding-window script with a 50 ms context timeout.
- **Fail-closed tiers** (OTP request, OTP verify, onboard): Redis unavailable → 503 backed by an
  in-memory per-IP token bucket.
- **Fail-open tiers** (session, global API): Redis unavailable → allow traffic + increment
  `ratelimit_failopen_total`.
- **Bot defense**: Turnstile server-side verification, honeypot field, proof-of-work challenges,
  risk scoring, dwell-time thresholds — all configurable via Doppler, rolled out in shadow mode
  first.

See `docs/adr/0029-rate-limiting-and-abuse-resistance.md` and `docs/specs/015-ratelimit-api-contract.md`.

---

## 7. Error contract

Every non-2xx response uses the canonical envelope:

```json
{
  "code": "invalid_request",
  "message": "human-readable failure description",
  "errors": {},
  "request_id": "optional-correlation-id",
  "details": {}
}
```

- `code` is lowercase `snake_case`.
- `errors` is always present (empty object if none).
- Rate-limit, bot-defense, and readiness failures all route through the central error handler.
- Errors are mapped with `errors.As`, not unchecked type assertions.

See `docs/specs/019-backend-production-contract.md` §1 and `.pi/skills/error-contract/SKILL.md`.

---

## 8. Folder tour

### Backend (`backend/`)

| Path | Purpose |
|------|---------|
| `cmd/api` | API entry point (`main.go`) |
| `cmd/seed` | Standalone seed entry point |
| `internal/app` | Composition root: `App`, `New`, `Start`, middleware chain, route registration |
| `internal/auth` | Auth domain: handler, service, store |
| `internal/education` | Education domain: handler, service, store |
| `internal/platform` | Shared infra: config, db, redis, logger, httpserver, metrics, health, ratelimit, botdefense, brevo, turnstile, outbox, validation, apperr, email, crypto |
| `internal/platform/store/gen` (per domain) | sqlc-generated queries |
| `migrations/` | goose SQL migrations |
| `seed/` | Seed SQL for global and per-school reference data |
| `docs/swagger.json`, `swagger.yaml` | Generated OpenAPI (do not hand-edit) |

### Frontend (`frontend/`)

| Path | Purpose |
|------|---------|
| `src/app/api/` | Next.js BFF API routes (proxy to Go backend) |
| `src/app/api/auth/` | otp request/verify, onboard, logout |
| `src/app/api/education/` | countries, schools, systems |
| `src/app/login`, `src/app/onboarding`, `src/app/schools` | App pages |
| `src/features/*` | Feature slices: auth, countries, education-systems, schools, students (each with api, components, hooks, schemas, types) |
| `src/components/ui` | Shadcn UI primitives |
| `src/lib/generated/api.ts` | Generated frontend API types from `backend/docs/swagger.json` — **never hand-edit** |
| `src/lib/api/client.ts` | Central API client + error handling |

---

## 9. Key contracts to respect

| Area | Source of truth |
|------|-----------------|
| Error response shape | `docs/specs/019-backend-production-contract.md` §1 |
| Config: no defaults, validate at startup | `AGENTS.md`, `config.validate()` |
| Layering: handler → service → store | `AGENTS.md`, `docs/specs/019-backend-production-contract.md` §9 |
| Generated API types | Never hand-edit `frontend/src/lib/generated/api.ts`; regenerate via `make generate-frontend-types` |
| Rate-limit key namespaces | `docs/specs/019-backend-production-contract.md` §7 |
| Email normalization | `email.NormalizeEmail` (one canonical function) |
| Swagger annotations | Add `@Router`/`@Summary`/`@Param`/`@Success` to new/changed endpoints |

---

## 10. Common first tasks

- **Add a new backend endpoint:** add swagger annotations to the handler, register the route in
  `app.registerRoutes`, implement handler → service → store, run `make generate-swag` and
  `make generate-frontend-types`, commit the regenerated artifacts.
- **Add a new env var:** add to Doppler, read via `firstNonEmpty` in `config.go` (no default),
  add to `config.validate()` if required, update `docs/secrets.md`.
- **Add a migration:** write the SQL under `backend/migrations/`, run goose locally against a real
  Postgres 18, add integration test coverage, update `docs/adr/0020` if the model changes.
- **Run tests:** `cd backend && go test ./...`; `cd frontend && pnpm typecheck`. Integration tests
  (testcontainers, Postgres 18 + Redis 7) run locally only: `cd backend && go test -tags=integration ./...`.

---

## Related documents

- `docs/auth-flow.md` — detailed OTP signup/signin/onboarding flow
- `docs/adr/0006-bff-proxy-architecture.md` — BFF proxy architecture
- `docs/security.md` — security overview and threat model
- `docs/local-dev.md` — local development runbook
- `docs/deployment.md` — production deployment overview
- `docs/secrets.md` — env var reference
- `AGENTS.md` — agent/contract rules (config, testing, git workflow)
