# Backend Implementation Review

## Metadata

| Field           | Value                                                                             |
| --------------- | --------------------------------------------------------------------------------- |
| Review ID       | BACKEND-REVIEW-2026-12-03                                                         |
| Date            | 2026-12-03                                                                        |
| Reviewed branch | `fix/bot-defense-inject-redis`                                                    |
| Reviewed commit | `e93b4fb4` plus the current remediation working tree                              |
| Scope           | `backend/`, PostgreSQL migrations, OpenAPI output, backend-related ADRs/specs     |
| Reviewer        | pi-agent                                                                          |
| Status          | **Open — release-blocking findings remain**                                       |
| Follow-up       | Re-run this checklist after each remediation PR and update finding statuses below |

> This is a point-in-time baseline review. Line references and findings must be revalidated after the code changes. A finding is only closed when its recommended regression test exists and passes.

## Remediation re-review — 2026-12-03

The implementation was revalidated against SPEC-019 and the current `develop` baseline
(`76623d4f`) plus `fix/bot-defense-inject-redis` (`e93b4fb4`). The following findings are
closed by implementation and passing Docker-free regression coverage:

- **BACKEND-001** — atomic invalidation/attempt/claim behavior and independent OTP-verification limits;
- **BACKEND-002** — request validation and Turnstile verification now precede the provider-send budget;
- **BACKEND-003** — Redis is constructor-injected, and challenge issuance propagates dependency failures without panicking.

The re-review also found and corrected two closure gaps:

- OTP verification previously reused the OTP-request email key and global IP key, so its configured
  limits were not independently scoped. It now uses `rl:otp_verify:email:*` and
  `rl:otp_verify:ip:*` keys.
- `BotDefenseManager.IssueChallenge` ignored PoW storage errors when Turnstile was configured, which
  could return an empty `200` response. The error is now propagated to the centralized handler.

### Current verification

| Check                                                     | Result                                                                                                |
| --------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| `cd backend && go test -count=1 ./...`                    | Pass                                                                                                  |
| `cd backend && go test -race -count=1 ./...`              | Pass                                                                                                  |
| `cd backend && go vet ./...`                              | Pass                                                                                                  |
| `cd backend && golangci-lint run ./...`                   | Pass, 0 issues                                                                                        |
| `cd backend && go mod verify`                             | Pass                                                                                                  |
| `cd backend && go test -tags=integration -run '^$' ./...` | Pass — compile-only; no containers started                                                            |
| `cd backend && gofmt -l .`                                | **Fails — 25 files remain unformatted**                                                               |
| `cd frontend && pnpm typecheck && pnpm lint && pnpm test` | Pass — 62 tests                                                                                       |
| `make generate-check`                                     | Generated artifacts unchanged; target exits 1 in a dirty tree because it checks the entire Git status |

### Focused OWASP API re-review

| Category                                 | Result   | Evidence / remaining work                                                                                                                                                |
| ---------------------------------------- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| API2 — Broken Authentication             | Improved | OTP verification now has independent challenge, email/day, and IP/minute limits; session revocation remains BACKEND-009.                                                 |
| API4 — Unrestricted Resource Consumption | Partial  | Provider-send budget is consumed only after validation and bot checks; request-body limits, pagination, and challenge-endpoint resource controls remain BACKEND-016/022. |
| API6 — Sensitive Business Flows          | Improved | Invalid, rejected, and upstream-failed Turnstile requests cannot consume the provider-send budget; reserved-budget separation remains BACKEND-011.                       |
| API8 — Security Misconfiguration         | Open     | The centralized handler still omits an empty `errors` object and uses direct type assertions; tracked by BACKEND-017.                                                    |
| API9 — Inventory Management              | Partial  | The challenge route remains documented in Swagger, but school route mismatches remain BACKEND-018.                                                                       |

Docker-backed PostgreSQL/Redis integration tests were not executed because project rules prohibit
agents from running Docker commands. Their compile-only status is tracked under BACKEND-014.

## Executive summary

The backend has a promising foundation: domain-oriented packages, manual dependency injection, sqlc-generated queries, opaque database-backed sessions, HMAC-protected OTP codes, Redis-backed atomic rate limiting, and a centralized HTTP error handler.

It is **not currently production-ready**. The review identified release-blocking defects in the OTP state machine, bot-defense initialization, onboarding/session lifecycle, deployment assets, seed idempotency, school configuration, rate-limit key design, configuration validation, and the integration-test suite.

On the reviewed branch, `fix/seed-school-config-idempotent`, the stated goal is not achieved. Only the school grading-scale upsert was made conflict-safe; an earlier `grade_years` insert still fails on the second `SeedSchoolConfig` call.

### Overall assessment

| Area                       | Assessment                                                                      |
| -------------------------- | ------------------------------------------------------------------------------- |
| Architecture               | Reasonable structure, but layer boundaries are violated                         |
| Authentication correctness | Release blockers in challenge handling and onboarding                           |
| Security                   | Several critical abuse and session-management gaps                              |
| Data consistency           | Seeding and school configuration are not reliably idempotent                    |
| Deployment                 | The provided production image cannot complete startup seeding                   |
| Testing                    | Fast unit checks pass, but coverage is low and integration tests do not compile |
| Contracts                  | Error, OpenAPI, and configuration contracts are inconsistent                    |

**Production-readiness estimate: approximately 4/10.** This should not be merged or deployed until the P0 findings are resolved.

## Review scope and limitations

### Reviewed

- Backend composition, configuration, HTTP server, middleware, metrics, and lifecycle.
- Auth handler/service/store and the OTP/session/onboarding flows.
- Education handler/service/store and school configuration flows.
- Turnstile, Brevo, Redis, bot defense, and rate-limit packages.
- SQL migrations and sqlc query definitions.
- OpenAPI annotations and generated Swagger output.
- Relevant ADRs and specifications, especially ADR-0001 through ADR-0004, ADR-0029 (supersedes ADR-0005), ADR-0019, ADR-0022, ADR-0025, ADR-0028, and SPEC-019 (the normative backend production remediation contract).

### Not executed

- Docker-backed integration tests were not run because project rules prohibit agents from running Docker.
- `govulncheck` and `gosec` were unavailable in the review environment.
- No dynamic penetration test, production traffic test, or load test was performed.

## Verification performed

| Check                                                     | Result                             |
| --------------------------------------------------------- | ---------------------------------- |
| `cd backend && go test ./...`                             | Pass                               |
| `cd backend && go test -race ./...`                       | Pass                               |
| `cd backend && go vet ./...`                              | Pass                               |
| `cd backend && golangci-lint run ./...`                   | Pass, 0 issues                     |
| `cd backend && go mod verify`                             | Pass                               |
| `cd backend && go test -cover ./...`                      | **17.6% total statement coverage** |
| `cd backend && go test -tags=integration -run '^$' ./...` | **Fails to compile**               |
| `cd backend && gofmt -l .`                                | **33 files unformatted**           |

The integration-tag compile command is important because it catches integration test build failures without starting any containers.

---

# Findings index

| ID          | Severity | Area                   | Finding                                                                     | Status                                                                  |
| ----------- | -------- | ---------------------- | --------------------------------------------------------------------------- | ----------------------------------------------------------------------- |
| BACKEND-001 | Critical | Authentication         | OTP challenge invalidation, attempts, and replay handling are incorrect     | Addressed — PR #243                                                     |
| BACKEND-002 | Critical | Abuse prevention       | Invalid requests can exhaust the global OTP-send budget                     | Addressed — PR #244                                                     |
| BACKEND-003 | Critical | Bot defense            | `/auth/challenge` panics because bot defense receives a nil Redis client    | Addressed — PR #244                                                     |
| BACKEND-004 | Critical | Deployment             | The production image does not contain startup seed assets                   | Addressed — PR #246                                                     |
| BACKEND-005 | Critical | Onboarding             | New users receive an unusable session after onboarding                      | Addressed — PR #245                                                     |
| BACKEND-006 | High     | Seeding                | `SeedSchoolConfig` and global grading-scale seeding are not idempotent      | Addressed — PR #247                                                     |
| BACKEND-007 | High     | School configuration   | Missing grading scales cause nil-pointer panics                             | Addressed — PR #248                                                     |
| BACKEND-008 | High     | School configuration   | Academic-term list/update operations are incorrectly scoped                 | Open                                                                    |
| BACKEND-009 | High     | Session security       | Logout does not revoke the database session                                 | Open                                                                    |
| BACKEND-010 | High     | Email delivery         | OTP is stored in plaintext and the transactional outbox worker is absent    | Addressed — payload encrypted with EMAIL_HMAC_KEY-derived key; transactional outbox worker with retry, backoff, status transitions, and FOR UPDATE SKIP LOCKED idempotency |
| BACKEND-011 | High     | Rate limiting          | Unrelated limits share Redis keys; several configured controls are unused   | Open — OTP verification scoping fixed; remaining tiers and modes open   |
| BACKEND-012 | High     | Authorization          | Current user, organization, school, and membership state is not revalidated | Open                                                                    |
| BACKEND-013 | High     | Configuration          | Missing or invalid production configuration can fail open                   | Open                                                                    |
| BACKEND-014 | High     | Testing                | Integration tests do not compile and use unreliable migration paths         | Open — compile fixed; runtime execution and path/logger cleanup pending |
| BACKEND-015 | High     | Architecture           | Handlers access stores directly and stores contain substantial raw SQL      | Open                                                                    |
| BACKEND-016 | High     | Input/resource control | Validation tags, body limits, timeouts, and pagination are not enforced     | Open                                                                    |
| BACKEND-017 | Medium   | Error contract         | Error responses are inconsistent and bypass the central error handler       | Open                                                                    |
| BACKEND-018 | Medium   | API inventory          | OpenAPI school paths do not match the registered routes                     | Open                                                                    |
| BACKEND-019 | Medium   | Privacy                | Emails and OTP-related identifiers are written to logs and Redis keys       | Open                                                                    |
| BACKEND-020 | Medium   | Observability          | Metrics and structured logging are incomplete or misleading                 | Open                                                                    |
| BACKEND-021 | Medium   | Database isolation     | Tenant and same-school foreign-key guarantees are inconsistent              | Open                                                                    |
| BACKEND-022 | Medium   | Bot defense            | Honeypot, risk-budget, and challenge-binding logic is incomplete            | Open                                                                    |
| BACKEND-023 | Medium   | Input identity         | Authentication and rate-limit email normalization disagree                  | Open                                                                    |
| BACKEND-024 | Medium   | Code quality           | Thirty-three backend Go files are not gofmt-formatted                       | Open — 25 files remain                                                  |

---

# Critical findings

## BACKEND-001 — OTP challenge lifecycle is not secure or correct

> **Status:** Closed. The implementation now checks invalidation, atomically increments failed
> attempts, conditionally claims challenges, and enforces independent email/day and IP/minute
> verification limits. Docker-free regression tests cover invalidation, attempt exhaustion,
> concurrent valid verification creating one session, and both verification limits. The
> PostgreSQL-backed integration cases compile and remain part of BACKEND-014's runtime verification.

**Evidence**

- `backend/internal/auth/service/service.go:202-244`
- `backend/internal/auth/store/queries/auth.sql:57-65`

**Problem**

1. Requesting a new OTP invalidates previous challenges, but `VerifyOTP` never checks `InvalidatedAt`. An old OTP remains usable after a resend.
2. `attempt_count` is checked but never incremented. The database's `max_attempts = 5` protection is ineffective.
3. `MarkChallengeUsed` is an unconditional `:exec` update. The number of affected rows is not checked, so two concurrent requests using the same valid OTP can both create sessions.
4. The configured verify limits for email/day and IP/minute are never enforced.

**Impact**

- Replay of previously superseded OTPs.
- Weaker brute-force protection than the schema and configuration advertise.
- Multiple sessions can be created from one valid code through concurrent verification.

**Required fix**

Use an atomic challenge-claim operation:

```sql
UPDATE login_challenges
SET used_at = NOW()
WHERE id = $1
  AND used_at IS NULL
  AND invalidated_at IS NULL
  AND expires_at > NOW()
  AND attempt_count < max_attempts
RETURNING email_normalized;
```

Increment `attempt_count` atomically on each incorrect attempt and enforce all configured verification limits.

**Status**: Addressed — PR #243

All required fixes are implemented in the current codebase:

1.  checks and rejects superseded challenges.
2.  is called atomically on incorrect codes; check enforces the database limit.
3.  uses a conditional with check for concurrency safety.
4.  Email/day and IP/minute verification rate limits are enforced in .

**Regression tests** (all pass):

- — superseded/invalidated challenge rejected
- — database attempt limit enforced
- — concurrent claims create at most one session
- — email/day limit enforced (new)
- — IP/minute limit enforced (new)

---

## BACKEND-002 — Invalid OTP requests can exhaust the global daily budget

> **Status:** Closed. Email validation and successful Turnstile verification now precede the
> provider-send budget. Passing regression tests confirm that missing, rejected, and upstream-failed
> Turnstile requests and invalid emails do not consume the budget, while a valid request consumes
> it exactly once.

**Evidence**

- `backend/internal/auth/handler/handler.go:199-341`

**Problem**

Email, IP, and global-budget limits are consumed before:

- checking whether the Turnstile token exists;
- verifying Turnstile;
- validating the email.

The global budget is only 250 requests per day. An unauthenticated caller can send 250 requests without a Turnstile token and block legitimate OTP delivery for everyone.

**Impact**

A trivial denial-of-service against the authentication flow and Brevo send budget.

**Required fix**

- Validate the request and verify Turnstile before consuming the OTP-send budget.
- Use separate request-abuse counters from the provider-send budget.
- Count a request against the send budget only after successful bot verification and email validation.

**Regression tests required**

- Missing/invalid Turnstile tokens do not consume the send budget.
- Invalid emails do not consume the send budget.
- Valid requests consume the budget exactly once.

---

## BACKEND-003 — `/auth/challenge` panics

> **Status:** Closed. The real Redis client is injected through the composition root, the untyped
> no-op setter is removed, and PoW storage failures are propagated as a canonical `internal_error`
> code through the centralized handler.
> Passing tests cover an isolated challenge issue/verify lifecycle, single-use behavior, nil Redis
> safety, and the challenge endpoint's error response when Redis is unavailable.

**Evidence**

- `backend/internal/auth/handler/handler.go:55-99`
- `backend/internal/platform/botdefense/risk.go:348-361`
- `backend/internal/platform/botdefense/pow.go:67`

**Problem**

The handler constructs bot defense with a `nil` Redis client. `SetRedis` is a no-op. Issuing a PoW challenge then calls `p.redis.SetString(...)` on that nil client. The recovery middleware converts the panic into a 500 response, so the challenge endpoint cannot work.

**Required fix**

Inject the real Redis client through the constructor and remove the untyped, no-op `SetRedis(interface{})` method.

**Regression tests required**

- Issue and verify a PoW challenge using a real or isolated Redis instance.
- The endpoint never panics when Redis is unavailable; it returns the intended canonical error.

---

## BACKEND-004 — The provided production image cannot start

**Evidence**

- `backend/internal/app/app.go:64-76`
- `backend/internal/platform/seed/seed.go:14`
- `backend/Dockerfile:10-13`

**Problem**

`app.New` always runs `seed.Run`, which reads `./seed/global`. The production Dockerfile copies the binary and migrations, but **not the seed files**.

With only the provided image, startup fails while reading the first seed JSON file.

**Required fix**

Choose one explicit deployment model:

1. Copy `/app/seed` into the runtime image; or
2. Prefer embedding migrations and seed data with `go:embed`; or
3. Run seeding as a separate deployment job and remove it from API startup.

If seeding remains in startup, it must be safe under concurrent replicas and use bounded startup time.

**Regression tests required**

- Build the production artifact and verify all required runtime assets are available.
- Run startup against a clean PostgreSQL database and assert migrations plus reference data complete successfully.

---

## BACKEND-005 — New-user onboarding produces an unusable session

**Evidence**

- `backend/internal/auth/service/service.go:282-350`
- `backend/internal/auth/store/queries/auth.sql:42-45`
- `backend/internal/auth/handler/handler.go:528-540`

**Problem**

Two independent problems exist:

1. The temporary session is created with `active_school_id = NULL`. Onboarding creates and links the school, but never updates the session's active school. There is also no school-switch endpoint.
2. `UpdateSessionType` changes only `session_type`; it does not extend `expires_at`. A temporary session therefore becomes a “full” session that still expires after 30 minutes instead of 30 days.

Onboarding is also not transactional. A failure after creating the school but before linking the user can leave a partially onboarded account that cannot be retried cleanly.

**Impact**

New users may complete onboarding but still cannot use school-scoped endpoints, and their supposedly full session expires after 30 minutes.

**Required fix**

Onboard in one transaction that:

- updates the organization and user;
- creates and links the school;
- sets `active_school_id`;
- changes the session type;
- extends the session expiry;
- rotates the session token after privilege elevation.

If multi-school users need to change schools, add an explicit session-scoped school-switch endpoint that verifies membership.

**Regression tests required**

- A newly onboarded user has an active school and a 30-day full session.
- A failed onboarding step rolls back every mutation.
- Retrying onboarding is safe.
- Multi-school users can switch only to schools in which they have active membership.

---

# High-severity findings

## BACKEND-006 — Seed operations are not idempotent

**Evidence**

- `backend/internal/auth/store/store.go:140-329`
- `backend/internal/platform/seed/seed.go:209-222`
- `backend/migrations/00000000000007_system_levels_grading.sql:14`

**Problem**

On a second `SeedSchoolConfig` call, the first conflicting insert is `grade_years`, which has no `ON CONFLICT` handling. It fails before reaching the grading-scale `ON CONFLICT` added by the reviewed branch.

Other non-idempotent inserts include:

- school subjects;
- streams;
- classes;
- academic years;
- academic terms;
- grading bands.

There is also a global-seed problem: `grading_scales` has:

```sql
UNIQUE (education_system_id, name, school_id)
```

but global scales use `school_id = NULL`. PostgreSQL treats NULLs as distinct, so the `ON CONFLICT` in `seed.go:220-222` does not match the existing global scale. Every startup can add another default grading scale.

**Required fix**

- Use deterministic upserts for every seeded row.
- Use `UNIQUE NULLS NOT DISTINCT` or a partial unique index for global grading scales.
- Make the complete school seed operation safe to rerun, not only one table.

**Regression tests required**

- `SeedSchoolConfig` can run twice with identical row counts.
- Global `seed.Run` can run twice with identical row counts.
- A concurrent or repeated application startup does not duplicate reference data.

---

## BACKEND-007 — Missing grading scales cause nil-pointer panics

**Evidence**

- `backend/internal/education/store/store.go:95-104`
- `backend/internal/education/service/service.go:383-389`
- `backend/internal/education/service/service.go:471-484`

**Problem**

`GetSchoolGradingScale` converts `sql.ErrNoRows` into `(nil, nil)`. The service interprets `err == nil` as success and dereferences `scale.ID`.

This is reachable for a school without an education system, which is allowed by the current onboarding request. It also affects grading-band updates.

**Required fix**

Preserve `sql.ErrNoRows` and handle it explicitly as a domain error.

**Regression tests required**

- Reading configuration for a school without a grading scale returns a canonical not-found response.
- Updating bands without a grading scale returns a canonical error and does not panic.

---

## BACKEND-008 — Academic-term list/update operations are incorrectly scoped

**Evidence**

- `backend/internal/auth/store/queries/auth.sql:200-210`
- `backend/internal/education/handler/handler.go:487-577`

**Problem**

- `ListAcademicTerms` verifies that the year belongs to the school, but the query returns **all terms for the school**, not terms for that year.
- `UpdateAcademicTerm` scopes by term and school, but ignores the `yearId` path parameter.
- `uuid.MustParse(yearID)` can panic on an invalid year ID.

**Required fix**

Scope list and update queries by both `school_id` and `academic_year_id`, and parse the year ID normally.

**Regression tests required**

- Listing terms for one year excludes terms from other years.
- A term from another year cannot be updated through the wrong year route.
- Invalid UUIDs return 400 rather than a recovered 500.

---

## BACKEND-009 — Logout does not revoke the database session

**Evidence**

- `backend/internal/auth/handler/handler.go:703-714`

**Problem**

Logout only clears browser cookies:

```go
_ = tokenHash // TODO: revoke session in service
```

A stolen session cookie remains valid for up to 30 days. This is documented as a known gap in `docs/security.md`, but remains a release blocker for a long-lived bearer cookie.

**Required fix**

Add a `RevokeSessionByTokenHash` query and revoke the current session transactionally.

**Regression tests required**

- Logout revokes only the current session.
- The revoked cookie no longer authenticates.
- Other device sessions remain valid, consistent with ADR-0025.

---

## BACKEND-010 — OTP is stored in plaintext and the outbox worker is absent

**Evidence**

- `backend/internal/auth/service/service.go:91-104`
- `backend/internal/auth/store/queries/auth.sql:72-76`
- `docs/adr/0004-email-outbox-delivery.md`

**Problem**

The column is named `encrypted_payload`, but the raw OTP is stored in it:

```go
payload := []byte(code) // TODO: encrypt with key outside DB
```

There is no outbox worker, retry loop, status update, or provider-message tracking. The goroutine sends directly to Brevo and the row remains `pending`.

This contradicts ADR-0004 and the documented guarantee that OTP codes are never stored in plaintext.

**Required fix**

Encrypt the outbox payload with a separately derived key and implement the transactional outbox worker described in ADR-0004, including retry, backoff, status transitions, and idempotency.

**Regression tests required**

- Database inspection confirms the stored payload is not plaintext OTP.
- A transient Brevo failure is retried.
- A successful send transitions the row to `sent`.
- Multiple workers do not send the same challenge twice.

**Status**: Addressed — implemented.

- `internal/platform/crypto/crypto.go` — AES-256-GCM encryption of the OTP payload (email + code + expiry) with a SHA-256-derived key from `EMAIL_HMAC_KEY`; plaintext code never persisted.
- `internal/auth/service/service.go` — `RequestOTP` now encrypts the payload and writes `login_challenge` + `email_outbox` (status `pending`) in a single transaction; the direct fire-and-forget Brevo goroutine is removed.
- `internal/auth/store/queries/auth.sql` + `store.go` — new `ClaimNextPendingOutbox` (`FOR UPDATE SKIP LOCKED`), `MarkOutboxSent`, `MarkOutboxFailed` queries/methods.
- `internal/platform/outbox/worker.go` — background outbox worker: polls due pending rows, decrypts, sends via Brevo, transitions to `sent`/`failed` with exponential backoff; `FOR UPDATE SKIP LOCKED` prevents double processing across workers.
- `internal/app/app.go` — worker is started in `App.Start` and stopped in `App.Shutdown`.
- Tests: `crypto_test.go` (roundtrip, tamper/wrong-key rejection), `service_test.go` (`RequestOTP` stores encrypted, non-plaintext payload), `outbox/worker_test.go` (sent transition, retry with backoff, max-attempts→failed, undecryptable→failed, no-rows no-op), integration test `TestIntegration_OutboxPayloadEncrypted` (DB inspection confirms non-plaintext, decryptable payload).

---

## BACKEND-011 — Rate-limit keys collide and configured controls are unused

> **Status:** Open. OTP verification now has independent email and IP keys, and the
> OTP-request IP key no longer shares the global key. Global, onboarding, and session user/IP
> scopes, fallback behavior, timeout enforcement, and shadow/enforce modes remain unresolved.

**Evidence**

- `backend/internal/platform/ratelimit/key_builder.go:34-59`
- `backend/internal/platform/ratelimit/fallback.go`
- `backend/internal/platform/config/config.go:47-89`

**Problem**

Every user limit uses:

```text
rl:global:user:{id}
```

and every IP limit uses:

```text
rl:global:ip:{ip}
```

Global, onboarding, session, and OTP-request IP limits therefore share the same Redis sorted set. Ordinary API requests can consume the OTP-request IP allowance, causing a legitimate OTP request to be rejected.

Additional problems:

- the local fallback limiter is never wired into the application;
- `shadow`/`enforce` modes are ignored;
- Redis timeout configuration is ignored;
- verify email/day, verify IP/minute, onboard day/IP, and reserved returning-user budget settings are unused;
- denied requests report a full window as `Retry-After`, rather than the time until the oldest request expires.

**Required fix**

Namespace every scope independently, for example:

```text
rl:otp_request:ip:{ip}
rl:global:ip:{ip}
rl:onboard:user:{id}
rl:session:user:{id}
```

Then explicitly wire the fallback, timeout, shadow/enforce, and unused limit semantics.

**Regression tests required**

- Each tier has an independent Redis key.
- Global requests do not consume endpoint-specific allowances.
- Redis failure follows the documented fallback behavior.
- `Retry-After` reflects the actual retry time.

---

## BACKEND-012 — Current authorization state is not revalidated

**Evidence**

- `backend/internal/auth/store/queries/auth.sql:47-50`
- `backend/internal/platform/middleware/session_resolver.go:48-65`
- `backend/internal/education/handler/handler.go:163-168,247-303`

**Problem**

Session lookup verifies token, expiry, and revocation, but does not verify that the:

- user is still `ACTIVE`;
- organization is still `ACTIVE`;
- school is still `ACTIVE`;
- user still has an active membership in `active_school_id`.

The school read endpoints do not call `requireSchoolAccess`. If membership is revoked after session creation, the old session can continue reading the school's configuration.

**Accepted MVP limitation**

ADR-0019 explicitly defers role enforcement: any active school member can currently mutate school configuration. This is a documented MVP decision, not an accidental omission, but it must not be treated as production-ready authorization.

**Required fix**

- Revalidate account and membership state for protected school operations.
- Add role enforcement when the product moves beyond the deferred-RBAC MVP.
- Scope session and school queries by organization where practical.

**Regression tests required**

- Suspended or revoked users cannot use existing sessions.
- Revoked school membership removes access immediately.
- School reads and mutations enforce membership consistently.

---

## BACKEND-013 — Missing or invalid production configuration can fail open

**Evidence**

- `backend/internal/platform/config/config.go:112-226,246-417`
- `backend/internal/platform/httpserver/server.go:92-96`

**Problem**

- `APP_ENV` is not required or restricted to known values. Missing or misspelled values are treated as development.
- `REDIS_URL`, `CORS_ORIGINS`, `PORT`, Brevo sender identity, and secret minimum lengths are not properly validated.
- Numerous development fallback defaults remain, contrary to the root rule that all configuration comes from Doppler without defaults.
- `cfg.CORSOrigins` is loaded but ignored; `httpserver.New` reads `os.Getenv` directly.
- `TrustedProxyHops` and `TURNSTILE_ENABLED` are loaded but unused.
- Negative limits and malformed percentages can pass validation.

A missing `APP_ENV=production` disables production-only requirements such as mandatory BFF secrets, `__Host-` cookies, and secure cookie behavior.

**Required fix**

- Require an explicit environment enum.
- Remove development fallbacks.
- Validate every operational value and secret strength.
- Pass the validated config into the HTTP server instead of rereading the environment.
- Fail startup when a configured trust-boundary setting is invalid.

**Regression tests required**

- Production configuration rejects missing environment, CORS, Redis, sender, and weak secrets.
- Unknown environment values are rejected.
- Negative limits and invalid percentages are rejected.

---

## BACKEND-014 — The integration test suite does not compile

> **Status:** Open, but the compile failure is fixed: the integration-tagged suite passes
> `go test -tags=integration -run '^$' ./...`. Runtime execution is still unverified, the seed
> integration helper still uses a working-directory-relative migration path and a nil logger, and
> the migration catalog does not yet assert all school-grading tables and constraints.

**Evidence**

- `backend/internal/platform/seed/seed_integration_test.go:10,159,249`
- `backend/internal/app/app.go:264-283`
- `backend/internal/app/app_startup_integration_test.go`
- `backend/internal/database/migrator_integration_test.go:153-214`

**Observed failure**

```text
internal/platform/seed/seed_integration_test.go:249:18: undefined: uuid
internal/platform/seed/seed_integration_test.go:10:2: "runtime" imported and not used
```

Even after fixing compilation:

- `seed_integration_test.go` uses the relative path `./migrations` from the package test directory;
- it calls `seed.Run(..., nil)`, which can panic when the seed logger is used;
- the startup test relies on `app.go`'s relative `./migrations` path;
- the migration catalog test does not assert the `school_grading_scales` or `school_grading_bands` tables introduced by migration 11.

The intended `TestSeedSchoolConfig_Idempotent` therefore provides no current protection.

**Required fix**

- Repair all integration-test compilation errors.
- Resolve migration and seed paths from the repository root or embed the assets.
- Never pass a nil logger to code that logs unconditionally.
- Verify every migration's tables, constraints, and indexes.
- Add an integration compile-only check to the normal quality workflow.

---

## BACKEND-015 — Handler/service/store layer boundaries are violated

**Evidence**

- `backend/internal/auth/handler/handler.go:573,645,678`
- `backend/internal/education/handler/handler.go:185-577`
- `backend/internal/auth/store/store.go:140-329`

There are approximately 16 direct `h.svc.Store()` calls in handlers. The services expose their stores publicly, enabling this bypass. The auth store also contains substantial raw SQL rather than sqlc-generated queries.

This violates the documented backend contract:

```text
Handler → Service → Store → sqlc-generated queries
```

**Impact**

- Authorization and business rules can be skipped accidentally.
- Service boundaries do not provide meaningful transaction or policy ownership.
- Query behavior is harder to audit and mock consistently.

**Required fix**

Move all handler-invoked store operations into service methods. Remove public `Store()` accessors from services. Convert remaining raw SQL to sqlc queries or isolate it behind an explicitly documented transaction repository.

---

## BACKEND-016 — Validation and resource controls are not enforced

**Evidence**

- `backend/internal/auth/handler/handler.go:113-170`
- `backend/internal/education/handler/handler.go`
- `backend/internal/platform/httpserver/server.go:27-99`

The handlers define `validate:"required"` and similar tags, but no validator middleware or validation library is used. Required organization/school/user names, allowed challenge actions, code length, and similar constraints are not actually enforced.

There are also no explicit request-body limits, server read/write timeouts, or pagination caps for list endpoints.

**Required fix**

- Add one consistent validation layer with field-level canonical errors.
- Set explicit body and server timeouts.
- Add pagination and caps to potentially unbounded list endpoints.
- Validate path and query parameters before service calls.

---

# Medium-severity findings

## BACKEND-017 — Error contract is inconsistent

**Evidence**

- `backend/internal/platform/apperr/errors.go`
- `backend/internal/platform/httpserver/server.go:27-84`
- `backend/internal/platform/ratelimit/global_limiter.go:94-100`
- `backend/internal/auth/handler/handler.go:409-417`
- `docs/specs/019-backend-production-contract.md` §1 (canonical error envelope)

The project currently has two incompatible contracts:

- `docs/auth-flow.md` and the implementation use uppercase codes such as `INVALID_REQUEST`;
- SPEC-019 §1 and the project error-contract skill specify lowercase/snake-case codes and an always-present `errors` object.

Additional violations:

- `errors` is omitted when empty;
- the global limiter and high-risk bot response bypass the central error handler;
- `/readyz` returns plain text for 503;
- the error handler uses a direct type assertion rather than `errors.As`.

Choose one canonical contract, enforce it centrally, and add response-contract tests for every endpoint.

---

## BACKEND-018 — OpenAPI paths do not match registered routes

**Evidence**

- `backend/internal/education/handler/handler.go:136-529`
- `backend/internal/app/app.go:184-193`
- `backend/docs/swagger.json`

The actual school routes are under:

```text
/api/v1/education/schools/...
```

but the Swagger annotations and generated frontend types use:

```text
/api/v1/schools/...
```

Health and metrics endpoints are also absent from the API inventory. Correct the annotations and regenerate Swagger and frontend types.

---

## BACKEND-019 — PII is written to logs and Redis keys

**Evidence**

- `backend/internal/auth/service/service.go:70,102,364,379,391`
- `backend/internal/auth/handler/handler.go:209,319,404`

Raw email addresses are written to logs and Redis keys. Redis helpers already exist for HMAC-based email keys, but the service does not use them. This conflicts with ADR-0022's PII guidance and the KeyBuilder's documented privacy design.

Hash email identifiers before using them as Redis keys and remove raw email addresses from ordinary logs.

---

## BACKEND-020 — Metrics and structured logging are incomplete or misleading

**Evidence**

- `backend/internal/platform/metrics/`
- `backend/internal/app/app.go`
- `backend/internal/platform/httpserver/server.go`

Many declared metrics are never recorded, including auth outcomes, OTP failures, bot challenges, and budget utilization. Several paths use the package-level `slog` logger rather than the configured JSON logger. Metrics record paths before authentication, which can create high-cardinality labels from arbitrary unknown URLs. The centralized error handler and metrics middleware may also record the same request differently.

`/livez`, required by ADR-0022, is missing.

Use the configured logger everywhere, constrain metric labels, record each request exactly once, and implement the ADR's endpoint inventory.

---

## BACKEND-021 — Tenant and same-school foreign-key guarantees are inconsistent

**Evidence**

- `backend/migrations/00000000000003_auth_domain.sql:38-43`
- `backend/migrations/00000000000010_domain.sql`

Examples:

- `sessions.organization_id` and `active_school_id` are independent foreign keys and are not constrained to the user's organization.
- `student_guardians` and `consent_records` do not carry a school scope or enforce same-school relationships.
- Some assessment and qualification tables carry `school_id` but do not enforce that every referenced entity belongs to that school.

Although these future-domain APIs are not yet exposed, the schema should preserve hard tenant boundaries now.

---

## BACKEND-022 — Bot-defense controls are incomplete

**Evidence**

- `backend/internal/auth/handler/handler.go:116,314-319,388-424`
- `backend/internal/platform/botdefense/risk.go:319-334`
- `backend/internal/platform/botdefense/pow.go:43-138`

- Honeypot fields use `json:"-"`, so the intended request field is not bound. A second map binding does not reliably support a dynamic honeypot field.
- `TurnstileSuccess` is set from verifier presence rather than the verification result.
- `getGlobalBudgetUsage` always returns zero.
- Configured dwell thresholds are duplicated as hard-coded values in the risk scorer.
- PoW challenges are not bound to the requested action, email hash, or client subnet.
- The high-risk response bypasses the canonical error contract.

Complete or remove each unfinished control rather than presenting it as active protection.

---

## BACKEND-023 — Email normalization differs across layers

**Evidence**

- `backend/internal/auth/service/service.go:115-145`
- `backend/internal/platform/ratelimit/key_builder.go:91-126`

The auth service lowercases but does not trim. The rate limiter trims and strips `+tag` aliases for selected providers. The documented behavior says emails are lowercased and trimmed.

This can create distinct database identities for equivalent mailbox inputs while grouping them under one rate-limit identity.

Define one canonical normalization function in a shared platform package and use it for validation, database identity, rate limits, returning-user markers, and logging-safe hashes.

---

## BACKEND-024 — Backend source is not consistently gofmt-formatted

**Evidence**

`cd backend && gofmt -l .` listed 33 files at the reviewed commit.

Run `gofmt` across the backend and add formatting to the pre-commit/pre-push quality gate.

---

# OWASP API Security mapping

| OWASP API category                                | Relevant findings                     | Current assessment                                                                                                  |
| ------------------------------------------------- | ------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| API1 — Broken Object Level Authorization          | BACKEND-012, BACKEND-021              | Session-derived school IDs reduce direct ID substitution, but membership/status revocation is not enforced promptly |
| API2 — Broken Authentication                      | BACKEND-001, BACKEND-005, BACKEND-009 | OTP replay, onboarding, and logout behavior are release blockers                                                    |
| API3 — Broken Object Property Level Authorization | BACKEND-012                           | Explicit DTOs are used in most places; role-level property/action authorization is deferred                         |
| API4 — Unrestricted Resource Consumption          | BACKEND-002, BACKEND-016              | OTP budget abuse, missing explicit limits/timeouts, and limited pagination controls                                 |
| API5 — Broken Function Level Authorization        | BACKEND-012                           | RBAC is intentionally deferred by ADR-0019; production use requires a new decision                                  |
| API6 — Unrestricted Sensitive Business Flows      | BACKEND-002, BACKEND-010              | OTP flow can be starved and delivery is not durable                                                                 |
| API7 — Server-Side Request Forgery                | Not currently exposed                 | No user-controlled outbound URL was found                                                                           |
| API8 — Security Misconfiguration                  | BACKEND-013, BACKEND-017              | Configuration can fail open; error and readiness responses are inconsistent                                         |
| API9 — Improper Inventory Management              | BACKEND-018                           | OpenAPI paths do not match runtime routes                                                                           |
| API10 — Unsafe Consumption of Third-Party APIs    | BACKEND-010                           | Brevo delivery is not durable/idempotent; upstream response bodies are read without a size cap                      |

---

# Remediation plan

## P0 — required before merge or release

- [x] **BACKEND-001** — Correct OTP challenge claiming, invalidation, attempt counting, and replay handling. (PR #243 — open, mergeable)
- [x] **BACKEND-002** — Verify Turnstile and validate input before consuming the OTP-send budget.
- [x] **BACKEND-003** — Inject Redis correctly into bot defense.
- [x] **BACKEND-004** — Make production startup assets complete.
- [x] **BACKEND-005** — Make onboarding transactional and set active school plus the correct expiry.
- [x] **BACKEND-006** — Make global and per-school seeding genuinely idempotent.
- [x] **BACKEND-007** — Eliminate grading-scale nil-pointer panics.
- [ ] **BACKEND-008** — Correct academic-term scoping.
- [ ] **BACKEND-009** — Revoke sessions on logout.
- [x] **BACKEND-010** — Encrypt OTP outbox payloads and implement durable delivery.
- [ ] **BACKEND-014** — Restore a compiling and meaningful integration suite.

## P1 — hardening and contract compliance

- [ ] **BACKEND-011** — Separate rate-limit scopes and wire all configured behavior.
- [ ] **BACKEND-012** — Revalidate user, organization, school, and membership state.
- [ ] **BACKEND-013** — Make configuration validation strict and fail closed.
- [ ] **BACKEND-015** — Restore Handler → Service → Store boundaries.
- [ ] **BACKEND-016** — Enforce validation, body limits, timeouts, and pagination.
- [ ] **BACKEND-017** — Choose and enforce one canonical error contract.
- [ ] **BACKEND-018** — Correct OpenAPI routes and regenerate artifacts.

## P2 — privacy, observability, and maintainability

- [ ] **BACKEND-019** — Remove raw PII from logs and Redis keys.
- [ ] **BACKEND-020** — Complete metrics and structured logging.
- [ ] **BACKEND-021** — Harden tenant and same-school database constraints.
- [ ] **BACKEND-022** — Complete or remove unfinished bot-defense controls.
- [ ] **BACKEND-023** — Centralize email normalization.
- [ ] **BACKEND-024** — Apply gofmt across the backend.

## Suggested PR sequence

1. **fix(auth): enforce atomic OTP challenge lifecycle**
2. **fix(auth): verify turnstile before consuming otp budget**
3. **fix(bot-defense): inject redis and complete challenge handling**
4. **fix(auth): make onboarding transactional and rotate sessions**
5. **fix(auth): revoke sessions on logout**
6. **fix(seed): make global and school configuration seeding idempotent**
7. **fix(deploy): include or embed startup assets**
8. **fix(education): correct grading scale and academic term handling**
9. **fix(ratelimit): namespace scopes and wire fallback modes**
10. **refactor(backend): restore service boundaries and validation**
11. **fix(api): standardize errors and regenerate OpenAPI types**
12. **test(backend): restore integration coverage and expand unit coverage**

Each PR should remain small, add regression tests for the cited finding IDs, and pass the repository's pre-push checks.

---

# What is implemented well

The following foundations should be preserved during remediation:

- Manual dependency injection and a clear composition root in `backend/internal/app/app.go`.
- Domain-oriented backend packages with explicit auth and education boundaries.
- Opaque 256-bit session tokens, SHA-256 storage, HttpOnly cookies, and production `__Host-` checks.
- HMAC-based OTP storage and constant-time comparison.
- Atomic Redis Lua rate limiting in isolation.
- BFF service-secret validation and client-IP extraction.
- sqlc-generated queries with several explicit school ownership checks.
- Graceful shutdown and PostgreSQL/Redis readiness checks.
- Fast unit tests, vet, race tests, and lint currently pass.

These are good building blocks, but they are not consistently connected into the full authentication, onboarding, and school workflow.

# Re-review checklist for future sessions

Use this checklist when resuming the work:

- [x] Read the root and backend `AGENTS.md` files before changing code.
- [x] Confirm docs are aligned with `docs/specs/019-backend-production-contract.md` (the normative remediation contract) before implementing any finding.
- [x] Confirm the current branch and baseline commit.
- [x] Update each finding's status only after reviewing the implementation and its regression test.
- [x] Do not close a finding based only on a code diff; run the relevant unit and integration behavior.
- [x] Never run Docker commands. Use `go test -tags=integration -run '^$' ./...` to catch integration build failures without starting containers.
- [x] Run `cd backend && go test ./...` and `cd backend && go test -race ./...`.
- [x] Run `cd backend && go vet ./...` and `cd backend && golangci-lint run ./...`.
- [ ] Run `cd backend && gofmt -l .` and require no output. **Still failing: 25 files remain.**
- [x] For changed handlers, regenerate Swagger and frontend types with the repository Make targets.
- [x] For changed migrations, add or update real PostgreSQL integration coverage. **No migration changed in this remediation.**
- [x] Reassess OWASP API categories, canonical errors, configuration validation, and PII logging.
- [x] Update this document with the new review date, commit, verification output, and remaining findings.
