# Agent Rules

## Secret Management & Config

- **Doppler injects all configuration at runtime.** No fallback defaults in `config.go` — every value comes from the environment (`firstNonEmpty` with no default string).
- Required values (`DATABASE_URL`, `BREVO_API_KEY`, `EMAIL_HMAC_KEY`, `SESSION_COOKIE_NAME`) are validated at startup in `config.validate()`.
- **`.env` files are strictly forbidden.** Doppler is the only source of configuration. Do not create, edit, or commit any `.env`, `.env.*`, or `*.env` file — locally or in CI. A pre-push compliance check fails if any `.env` file exists.

## Integration Tests

- Integration tests run **locally only** (not in CI) via testcontainers, which spins up real PostgreSQL and Redis containers.
- Run with: `cd backend && go test -tags=integration ./...`
- Requires Docker to be available locally.

## Database Version Standard

- **PostgreSQL 18** is the standard version everywhere: `docker-compose.yml`, integration tests, and any local dev DB.
- Integration tests in `backend/internal/auth/service/service_integration_test.go` must use `postgres:18` (testcontainers), matching `docker-compose.yml`.

## Git & Release Workflow

- **Conventional commits**: All commits must use conventional commit format (`feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`, etc.). Examples:
  - `feat: add Cloudflare Turnstile protection to OTP request flow`
  - `fix: add challengeId dependency to verifyOTP useCallback`
  - `docs: remove stale BASELINE docs`
- **No direct pushes to `main` or `develop`**: Always create a feature branch from `develop`, then open a pull request against `develop`. Never push directly to `main` or `develop`.
- **Small, well-documented PRs**: Keep commits focused on one logical change. PRs must be small, well-documented, and target `develop` (not `main`).
- **PRs against `develop`**: All feature work is merged into `develop` first. `main` is updated via release PRs from `develop`.
- **Pre-push compliance**: A lefthook pre-push hook runs `go vet`, `golangci-lint`, ESLint, `tsc`, and `go test -short`. All must pass before pushing.
- **CI on push/PR**: GitHub Actions runs unit tests on every push and PR to `main`. Do not push broken code.
- **Run tests before committing**: Always run `cd backend && go test ./...` and `cd frontend && pnpm typecheck` before committing.
- **No secrets in git**: Never commit real secret values to `.env` or any tracked file. Secrets are injected by Doppler at runtime; `.env` files are forbidden.
- **Push to main**: After local verification and pre-push hook success, push to `origin/main`. GitHub CI will validate.

## Other Rules

### Generated API Types

Frontend API types are generated from the backend OpenAPI spec (`backend/docs/swagger.json`) and must never be hand-edited.

- Add swagger annotations (`@Router`, `@Summary`, `@Param`, `@Success`, etc.) to new or changed backend handler endpoints.
- Run `make generate-swag` to regenerate `backend/docs/swagger.json` and `swagger.yaml`.
- Run `make generate-frontend-types` to regenerate `frontend/src/lib/generated/api.ts`.
- `make generate-check` runs in the pre-push hook and fails if generated frontend types have uncommitted changes — commit them before pushing.
- Never hand-edit `frontend/src/lib/generated/api.ts` — changes will be overwritten on regeneration.

### Middleware Architecture

Prevent tight coupling and bloat in middleware. Follow these rules:

- **Middleware is transport-layer only.** Pure `fiber.Handler` functions live in `backend/internal/platform/middleware/`. Domain/business logic (risk scoring, challenge issuance, crypto, Redis storage) lives in dedicated packages under `backend/internal/platform/` (e.g., `botdefense/`, `versioning/`, `ratelimit/`), not in middleware.
- **Never define middleware as a method on a handler.** Do not write `func (h *Handler) someMiddleware() fiber.Handler`. This couples the middleware to that handler's dependencies and prevents reuse. Construct middleware with explicit dependencies via a constructor function (e.g., `NewBotDefenseMiddleware(...)`), like `SessionResolver`.
- **Avoid coupling middleware to specific request DTOs.** If middleware needs request fields, use a callback/extractor pattern (e.g., `RequestExtractor func(c fiber.Ctx) (...)`) provided by the handler, so the middleware package doesn't import handler types.
- **Communicate via `c.Locals`, not return values.** Middleware stores results in fiber context locals; handlers read only what they need. This keeps middleware composable and decoupled from downstream handler logic.
- **Decompose into small, single-responsibility middleware.** One middleware should do one thing (e.g., assess risk, require Turnstile, verify PoW). Compose them on routes rather than building one monolithic middleware that parses, validates, scores, challenges, and blocks.
- **When adding bot defense (or similar cross-cutting concerns) to a new route, reuse the existing middleware chain** rather than duplicating logic inline in the handler.

### API Route Design

Prevent deep URL nesting that couples clients to internal domain structure and creates brittle client code.

- **No deep nesting**: API routes must not exceed 2 levels of path nesting (`/api/v1/{resource}/{id}`). Use query parameters for additional scoping instead of nested path segments.
- **Flat resource paths**: Prefer `/api/v1/schools` over `/api/v1/education/schools`. Group by resource, not internal domain package.
- **Query params for scoping**: Use `GET /api/v1/terms?schoolId=:id&yearId=:id` instead of `GET /api/v1/schools/:schoolId/academic-years/:yearId/terms`.
- **Version prefix consistency**: All API routes must use the `/api/v1` prefix. Frontend API calls must match the backend route prefix exactly.

### Detail Page Pattern

Detail views use an **intercepted parallel route** pattern so a client-side click from the list opens a side sheet overlay, while a hard refresh / direct URL visit loads a full page.

**File structure:**
```
frontend/src/features/{resource}/components/{resource}-detail-content.tsx   # shared presentational content
frontend/src/features/{resource}/components/{resource}-detail-sheet.tsx     # Sheet wrapper around content
frontend/src/app/(authorized)/{resource}/[id]/page.tsx                      # full page (hard refresh)
frontend/src/app/(authorized)/@overlay/(.){resource}/[id]/page.tsx          # side sheet overlay (client click)
```

**Rules:**
1. **`{resource}-detail-content.tsx`** — Pure presentational component in the feature module. Receives `{ resource }` prop only (no `onBack`, no navigation). Renders a single avatar, name, fields, badges, dates. **No Sheet, no routing logic, no navigation buttons.** The avatar is rendered here once; the sheet wrapper must not render a duplicate avatar.
2. **`{resource}-detail-sheet.tsx`** — Wraps content in `<Sheet><SheetContent side="right">`. Accepts `open`/`onClose` props. Header shows `SheetTitle` + `SheetDescription` text only (name/email, no duplicate avatar). Renders content component inside. Has a Close button in the footer that calls `onClose`. Used only by the overlay route.
3. **`{resource}/[id]/page.tsx`** — Standalone full page (hard refresh / direct URL). `'use client'`, extracts `id` via `usePathname()`, fetches via TanStack Query, renders content directly in `<div className="p-6">` (no Sheet). No back button — users landing directly use browser back.
4. **`@overlay/(.){resource}/[id]/page.tsx`** — Intercepted overlay route (client-side click from list). `'use client'`, extracts `id` via `usePathname()`, fetches via TanStack Query, renders sheet component. Close navigates back to the list via `router.push("/{resource}")`. Return `null` while loading/error so the list stays visible behind the sheet.
5. **Next.js 16 `params`** — `params` is a Promise in Next.js 16 route handlers. Always `await params` before destructuring `id` in API route handlers.
6. **API proxy** — Frontend calls `/api/{resource}` (Next.js BFF proxy). The Next.js API route adds `/v1` and proxies to `process.env.API_URL` + `/api/v1/{resource}/{id}`, attaching session cookie + BFF service secret. Never call the backend directly from the browser.

**Example commit messages for detail pages:**
- `feat: add owner detail as intercepted parallel route overlay`
- `fix: hard refresh loads full page detail, client-side click opens side sheet`

## Commands

- Run backend tests with: `cd backend && go test ./...`
- Run frontend typecheck with: `cd frontend && pnpm typecheck`
- Run integration tests with: `cd backend && go test -tags=integration ./...`
- Run startup integration test with: `cd backend && go test -tags=integration -v -run TestStartup ./internal/app/`
- Make changes via `edit`/`write` tools only
- No manual container management


## Startup Test Coverage

`backend/internal/app/app_startup_integration_test.go` (`TestStartup_AppCreatesSuccessfully`) verifies the full backend startup path:

1. Real PostgreSQL 18 via testcontainers + goose migrations
2. Real Redis 7 via testcontainers + `PING`
3. `app.New(cfg)` construction (the path that previously failed with `failed to create app: connect redis: connection refused`)
4. `/readyz` dependencies reachable (DB ping + Redis ping)
5. Graceful shutdown

Run it before/after changes to config, DB, or Redis startup logic.
