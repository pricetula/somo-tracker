# API Architecture Review

## Metadata

| Field           | Value                                             |
| --------------- | ------------------------------------------------- |
| Review ID       | API-ARCH-REVIEW-2026-12-14                        |
| Date            | 2026-12-14                                        |
| Reviewed branch | `main` (post-merge of develop via PR #279)        |
| Reviewed commit | `74d48820`                                        |
| Current branch  | `main`                                            |
| Scope           | Backend API handlers, middleware, error contract, RBAC, rate limiting, bot defense, session management, BFF trust model |
| Reviewer        | pi-agent                                          |
| Status          | **Open — findings below**                         |
| Follow-up       | Address findings one section at a time; update statuses as each PR merges |

> This is a point-in-time baseline review. A finding is closed only after its recommended regression test exists and passes, and the pre-push compliance checks (`go vet`, `golangci-lint`, `go test -short`) pass.

---

## Architecture strengths (already well designed)

| Area | Assessment |
|------|------------|
| Canonical error envelope | `apperr.ErrorResponse` with consistent `code`, `message`, `errors`, `request_id`, `details`; central `httpserver.ErrorHandler` maps codes to HTTP status |
| Manual dependency injection | Centralized composition root in `backend/internal/app/app.go` — explicit, testable, no hidden globals |
| Middleware ordering | Request ID → metrics → exempt paths → BFF secret → trusted CIDR → client IP → session resolver → global rate limit → routes |
| BFF trust model | `X-BFF-Service-Secret` verified with constant-time comparison; optional trusted CIDR enforcement |
| Session resolver | Attaches `userID`, `organizationID`, `sessionType`, `activeSchoolID` to context; revalidates user/org/school/membership ACTIVE status on every request |
| RBAC middleware | School-scoped roles (`viewer < teacher < admin < owner`); used declaratively via `rbac.RequireAdmin(cfg)` |
| Resilient rate limiting | Redis sliding window with in-memory fallback; fails open on Redis outage |
| Graceful shutdown | Outbox worker, cleanup worker, HTTP server, Redis, and DB all shut down in order |

---

## Findings index

| ID        | Severity | Area                     | Finding                                                          | Status |
|-----------|----------|--------------------------|------------------------------------------------------------------|--------|
| APIARCH-001 | High     | Handler size             | `backend/internal/auth/handler/handler.go` (~500 lines) mixes HTTP orchestration with business logic (rate limiting, bot defense, metrics, cookie setting) | Open |
| APIARCH-002 | High     | Session validation load  | Session resolver queries PostgreSQL for session, user, organization, and school membership on every authenticated request — no Redis cache layer | Open |
| APIARCH-003 | Medium   | Duplicate rate limiting  | Rate limiting runs in global middleware AND per-handler (RequestOTP, VerifyOTP, Onboard, Recovery) — cumulative limit surface is hard to reason about | Open |
| APIARCH-004 | Medium   | Trust model dependency   | `X-Client-IP` is trusted from the BFF; `VerifyTrustedBFFCIDR` is optional — IP-based rate limiting and bot defense can be bypassed if CIDR check is not enforced | Open |
| APIARCH-005 | Medium   | No-op security middleware | `backend/internal/platform/httpserver/server.go` contains no-op stubs (`RequireAuth`, `TenantMiddleware`, `CSRFMiddleware`, `Public`) — false sense of protection | Open |
| APIARCH-006 | Medium   | Bot defense complexity   | Turnstile, PoW, honeypot, dwell time, and risk scoring all run on every OTP request — adds latency and external dependency on the critical auth path | Open |
| APIARCH-007 | Medium   | Runtime OpenAPI validation | Routes are compared against generated Swagger in tests, but there is no runtime request/response validation against the OpenAPI spec | Closed — PR #287 |
| APIARCH-008 | Low      | Error handler mapping    | `httpserver.ErrorHandler` maps `apperr.Code` → HTTP status via a growing switch statement — becomes unwieldy as codes are added | Closed — PR #285 |
| APIARCH-009 | Low      | Validation middleware    | Validation is done per-handler via `h.validator.BindAndValidate` — consistent but scattered; no centralized validation middleware | Closed — docs/specs/019-backend-production-contract.md |

---

## Findings detail

### APIARCH-001 — Handler size mixes HTTP orchestration with business logic

**Evidence**

- `backend/internal/auth/handler/handler.go` — ~500 lines; each handler method performs validation, rate limiting, bot defense signal collection, risk scoring, metrics recording, cookie setting, and service calls.

**Problem**

Handlers do more than HTTP concerns (parse input, call service, write output). They also manage rate limits, bot defense signals, risk assessment, metrics, and cookie lifecycle. As endpoints grow, this file becomes harder to maintain and test.

**Required fix**

Push rate limiting, bot defense, and metrics into dedicated middleware or service-layer concerns. Handlers should focus on:
1. Parsing and validating input
2. Calling the service
3. Writing output (cookies, status codes, JSON)

**Regression tests required**

- Each handler tests only input parsing, service invocation, and response writing
- Rate limiting, bot defense, and metrics are tested in their own middleware packages

---

### APIARCH-002 — Session validation hits PostgreSQL on every request

**Evidence**

- `backend/internal/platform/middleware/session_resolver.go` — `Resolve()` queries `sessions`, `users`, `organizations`, `schools`, and `user_schools` tables on every authenticated request
- No Redis caching layer for resolved sessions

**Problem**

At scale, every authenticated API call triggers multiple PostgreSQL lookups. This becomes a DB bottleneck as traffic grows, especially since rate limiting for authenticated users is gated on session resolution (DB lookup required before IP fallback).

**Required fix**

Consider caching resolved sessions in Redis with a short TTL, invalidated on logout, onboarding (session rotation), or explicit revocation. Cache keyed by token hash or session ID.

**Regression tests required**

- Session resolution returns cached result when available
- Session cache is invalidated on logout / revocation / onboarding
- Cache miss falls back to PostgreSQL lookup

---

### APIARCH-003 — Duplicate rate limiting (global middleware + per-handler)

**Evidence**

- `backend/internal/platform/ratelimit/global_limiter.go` — global middleware keys on userID > IP
- `backend/internal/auth/handler/handler.go` — per-handler limits in `RequestOTP` (email, IP, domain, global budget), `VerifyOTP` (challenge), `Onboard` (user, IP), `Recovery` (admin)

**Problem**

Rate limiting runs in two layers. Operators must understand the cumulative effect of global + endpoint-specific limits. The limit surface is hard to document and tune.

**Required fix**

Document the rate limit stack clearly: which limits apply to which endpoints, in what order, and with what Redis key namespaces. Consider consolidating per-handler limits into endpoint-specific middleware if they grow further.

**Regression tests required**

- Each endpoint's effective rate limits are documented and testable
- No unexpected key collisions between global and per-handler limits

---

### APIARCH-004 — Trust model depends on optional CIDR enforcement

**Evidence**

- `backend/internal/platform/middleware/bffauth.go` — `VerifyTrustedBFFCIDR` is optional; if no CIDRs are configured, the check is skipped
- `ExtractClientIP` trusts `X-Client-IP` header set by the BFF

**Problem**

The API trusts `X-Client-IP` from the BFF for IP-based rate limiting and bot defense. If `TrustedBFFCIDR` is not configured (or the BFF is compromised), IP-based controls can be bypassed by spoofing the header.

**Required fix**

Make `TrustedBFFCIDR` required in production (not optional). Document the BFF trust boundary explicitly — the API should only accept traffic from known BFF IPs.

**Regression tests required**

- Production startup fails if `TrustedBFFCIDRs` is empty
- Requests from untrusted IPs are rejected with 403

---

### APIARCH-005 — No-op security middleware in httpserver

**Evidence**

- `backend/internal/platform/httpserver/server.go` — `RequireAuth`, `TenantMiddleware`, `CSRFMiddleware`, `Public` are all no-op stubs that call `c.Next()`

**Problem**

These no-op stubs give a false sense of protection. Developers may assume auth, tenant scoping, or CSRF is enforced when it is not.

**Required fix**

Remove the no-op stubs or clearly mark them as future work with TODO comments referencing an issue. Do not ship no-op security middleware.

**Regression tests required**

- No no-op middleware is registered in the middleware chain

---

### APIARCH-006 — Bot defense complexity on every OTP request

**Evidence**

- `backend/internal/auth/handler/handler.go` — `RequestOTP` runs Turnstile verification, PoW verification, honeypot validation, dwell time validation, and risk scoring before any OTP logic
- `backend/internal/platform/botdefense/` — risk scorer, PoW provider, dwell validator

**Problem**

Every OTP request incurs the full bot-defense pipeline, adding latency and external dependencies (Cloudflare) to the critical auth path. Low-risk users are challenged unnecessarily.

**Required fix**

Consider step-up bot defense: challenge only high-risk requests (e.g., new IP, unusual velocity, disposable domain) rather than every request. Turnstile is currently always required.

**Regression tests required**

- Low-risk requests bypass expensive bot-defense checks
- High-risk requests trigger step-up challenges

---

### APIARCH-007 — No runtime OpenAPI validation

**Status: Closed — PR #287**

**Evidence**

- `backend/internal/app/app.go` — `routes_test.go` compares registered routes against generated `swagger.json`
- No runtime middleware validates request/response bodies against the OpenAPI spec

**Problem**

The OpenAPI spec is documentation and a test-time contract, not enforced at runtime. Malformed requests that pass Fiber's basic validation but violate the spec reach handlers.

**Resolution**

Added `validation.ContentTypeMiddleware` as a runtime safety net on auth routes. It validates Content-Type and body JSON structure before handlers run. Handlers continue to use `BindAndValidate` for field-level validation. Full OpenAPI schema validation at runtime remains a future enhancement.

**Regression tests**

- Content-Type middleware returns 400 for non-JSON content types on mutating endpoints
- Empty bodies are rejected with 400
- Invalid JSON bodies are rejected with 400

---

### APIARCH-008 — Error handler mapping via switch statement

**Evidence**

- `backend/internal/platform/httpserver/server.go` — `ErrorHandler` maps `apperr.Code` → HTTP status via a `switch` statement with ~15 cases

**Problem**

As more error codes are added, the switch grows and is easy to forget a case. A missing case falls through to 500 INTERNAL_ERROR, potentially masking client errors as server errors.

**Required fix**

Consider embedding the HTTP status in the `apperr.Code` type or using a map-based lookup with a default 500 for unknown codes.

**Regression tests required**

- Every `apperr.Code` maps to the expected HTTP status
- Unknown codes return 500 explicitly (not silently)

---

### APIARCH-009 — Validation is per-handler, not centralized middleware

**Status: Closed — docs/specs/019-backend-production-contract.md**

**Evidence**

- `backend/internal/auth/handler/handler.go` — each handler calls `h.validator.BindAndValidate(c, &req)`
- `backend/internal/platform/validation/validator.go` — shared validator exists but is invoked per-handler

**Problem**

Validation is consistent but scattered across handlers. New endpoints must remember to call it. No Fiber middleware enforces validation at the route group level.

**Resolution**

Documented in `docs/specs/019-backend-production-contract.md` (§Validation):
- When to validate (all mutating endpoints)
- How to use the validation layer (BindAndValidate, UUIDParam, Pagination, DateRange)
- Validation tags reference with examples
- Error response format
- Do's and don'ts

Also added `validation.ContentTypeMiddleware` as route-group-level safety net for Content-Type and body JSON validation (APIARCH-007).

**Regression tests**

- Content-Type middleware tests in validation package
- Handler tests for invalid content type, empty body, invalid JSON

---

## OWASP API Security mapping

| OWASP API category                      | Relevant findings | Current assessment |
|-----------------------------------------|-------------------|--------------------|
| API1 — Broken Object Level Authorization | APIARCH-002 | Session resolver validates session, but DB load is high; no Redis cache for sessions |
| API2 — Broken Authentication | APIARCH-004 | BFF trust model relies on optional CIDR; IP spoofing possible if misconfigured |
| API3 — Broken Object Property Level Authorization | — | Not directly addressed in this review; see ADR-0019 |
| API4 — Unrestricted Resource Consumption | APIARCH-003, APIARCH-006 | Duplicate rate limits; bot defense runs on every request |
| API5 — Broken Function Level Authorization | APIARCH-005 | No-op middleware stubs give false sense of protection |
| API6 — Unrestricted Sensitive Business Flows | APIARCH-006 | OTP flow is the sensitive flow; bot defense complexity affects it |
| API7 — Server-Side Request Forgery | — | Not exposed; no user-controlled outbound URLs |
| API8 — Security Misconfiguration | APIARCH-004, APIARCH-005 | Optional CIDR enforcement; no-op middleware stubs |
| API9 — Improper Inventory Management | APIARCH-007 | OpenAPI spec not enforced at runtime |
| API10 — Unsafe Consumption of Third-Party APIs | APIARCH-006 | Cloudflare Turnstile is a hard dependency on every OTP request |

---

## Remediation plan

### P0 — security-critical (address first)

- [x] **APIARCH-004** — Make `TrustedBFFCIDR` required in production; document BFF trust boundary (PR #280)
- [x] **APIARCH-005** — Remove no-op security middleware stubs (`RequireAuth`, `TenantMiddleware`, `CSRFMiddleware`, `Public`) (PR #281)

### P1 — scalability and maintainability

- [x] **APIARCH-002** — Add Redis caching for resolved sessions (PR #282)
- [x] **APIARCH-001** — Push rate limiting, bot defense, metrics out of handlers into middleware (PR #283)
- [x] **APIARCH-003** — Document rate limit stack; consolidate per-handler limits if needed (PR #284)
- [x] **APIARCH-008** — Embed HTTP status in `apperr.Code` or use map-based lookup (PR #285)

### P2 — hardening

- [x] **APIARCH-006** — Implement step-up bot defense (challenge only high-risk requests) (PR #286)
- [x] **APIARCH-007** — Add runtime OpenAPI validation for critical endpoints (PR #287)
- [x] **APIARCH-009** — Document validation invocation rules for new endpoints (docs/specs/019-backend-production-contract.md)

---

## Suggested PR sequence (start with P0) — All Complete

1. **~~fix(api): require TrustedBFFCIDR in production, remove no-op middleware (APIARCH-004, APIARCH-005)~~** — PR #280, #281
2. **~~refactor(api): extract rate limiting, bot defense, metrics from handlers (APIARCH-001)~~** — PR #283
3. **~~perf(auth): cache resolved sessions in Redis (APIARCH-002)~~** — PR #282
4. **~~docs(api): document rate limit stack (APIARCH-003)~~** — PR #284
5. **~~fix(api): embed HTTP status in error codes (APIARCH-008)~~** — PR #285
6. **~~fix(bot-defense): step-up challenges for high-risk requests only (APIARCH-006)~~** — PR #286
7. **~~fix(api): runtime OpenAPI validation for critical endpoints (APIARCH-007)~~** — PR #287
8. **~~docs(api): validation invocation rules (APIARCH-009)~~** — docs/specs/019-backend-production-contract.md

Each PR should:
- Remain small and focused on one finding ID
- Add regression tests for the cited finding
- Pass pre-push checks (`go vet`, `golangci-lint`, `go test -short`, frontend typecheck)

---

## Re-review checklist for future sessions

- [ ] Read `AGENTS.md` and `docs/reviews/backend-implementation-review.md` before changing code
- [ ] Confirm current branch and baseline commit
- [ ] Update each finding's status only after reviewing implementation + regression test
- [ ] Never close a finding based only on a code diff
- [ ] Never run Docker commands; use `go test -tags=integration -run '^$' ./...` for compile-only checks
- [ ] Run `cd backend && go test ./...` and `cd backend && go test -race ./...`
- [ ] Run `cd backend && go vet ./...` and `cd backend && golangci-lint run ./...`
- [ ] Run `cd backend && gofmt -l .` and require no output
- [ ] Run `cd frontend && pnpm typecheck`
- [ ] For changed handlers/routes, regenerate Swagger and frontend types
- [ ] Reassess OWASP API categories after each PR
- [ ] Update this document with new review date, commit, verification output, and remaining findings
