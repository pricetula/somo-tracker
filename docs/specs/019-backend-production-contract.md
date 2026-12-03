# SPEC-019: Backend Production Remediation Contract

## Metadata

| Field | Value |
|---|---|
| id | SPEC-019 |
| title | Backend Production Remediation Contract |
| status | approved |
| date | 2026-12-03 |
| owner | backend |
| depends_on | docs/reviews/backend-implementation-review.md, docs/adr/0029-rate-limiting-and-abuse-resistance.md, docs/adr/0003-session-management.md, docs/adr/0004-email-outbox-delivery.md, docs/adr/0019-rbac-authorization.md, docs/adr/0022-observability.md, docs/adr/0025-session-concurrency.md, docs/adr/0028-school-id-resolved-from-session.md, docs/adr/0020-education-configuration-migrations-seeding.md |
| api_endpoint | ALL /api/v1/* |

## Summary

This document is the normative target contract for remediating
`docs/reviews/backend-implementation-review.md`. It resolves contradictions between the
authentication, session, email-outbox, rate-limiting, education-configuration, security, and
deployment documents before implementation begins.

This is a **target contract**, not a statement that the current implementation already complies.
The review remains the source of truth for implementation status. A finding closes only after
its required regression test exists and passes.

## Source-of-truth order

When documents disagree, use this order:

1. `AGENTS.md` files in the applicable layer.
2. This specification for the contracts it explicitly covers.
3. Accepted ADRs.
4. Approved feature specifications.
5. Operational guides, which describe the current deployed system.
6. Draft specifications, which are implementation notes and not normative.
7. Implementation review documents, which track findings rather than define desired behavior.

A document may be implemented only after its normative status and conflicts have been resolved.
Renaming or superseding a document does not close a review finding.

## Canonical contracts

### 1. Error response envelope

Every non-2xx API response must use the following JSON shape:

```json
{
  "code": "invalid_request",
  "message": "human-readable failure description",
  "errors": {},
  "request_id": "optional-correlation-id",
  "details": {}
}
```

Rules:

- `code` is stable, lowercase `snake_case`.
- `message` is safe for clients and does not expose internal causes.
- `errors` is always present. It maps a field name to one or more field-level messages.
- `request_id` is optional and is added by request middleware when available.
- `details` is optional and is reserved for endpoint-specific structured data, such as a
  proof-of-work challenge. It must not replace the required fields above.
- All error-producing paths, including rate limiting, bot-defense responses, readiness failures,
  and recovered panics, pass through the centralized error handler.
- Errors are mapped with `errors.As`; handlers do not use unchecked type assertions.
- OpenAPI annotations must describe this envelope rather than an untyped map.

The canonical code vocabulary is defined by `.pi/skills/error-contract/SKILL.md`.

### 2. Configuration and startup validation

- `APP_ENV` is required and must be exactly `development`, `test`, or `production`.
- Configuration values come from the environment only. `config.go` must not contain operational
  fallback defaults.
- Every configured secret, URL, origin, sender identity, limit, timeout, percentage, and trust
  setting is validated at startup.
- Production requires secure cookie names, secure cookie behavior, the BFF trust secret, and
  production-strength secret material.
- `CORS_ORIGINS` is required. A missing or empty origin list is a startup error; there is no
  wildcard fallback.
- The validated configuration object is passed into the HTTP server. Components do not reread
  environment variables.
- Negative limits, malformed percentages, invalid enum values, invalid trusted-proxy settings,
  and missing send-budget reservations fail startup.
- Environment examples in runbooks are deployment inputs, not code defaults.

### 3. Request validation and resource controls

- One validation layer validates JSON bodies, path parameters, and query parameters before
  business logic.
- Validation errors use the canonical envelope and identify the affected field in `errors`.
- UUID and other typed path parameters are parsed without `MustParse` or other panic paths.
- The HTTP server sets explicit request-body, read, write, and idle timeouts.
- List endpoints define a default page size, a maximum page size, and reject unbounded requests.
- Every external request has a bounded timeout and a bounded response-body read.

### 4. OTP request and challenge lifecycle

The request flow is ordered as follows:

1. Parse and validate the request body.
2. Normalize and validate the email.
3. Require and verify Turnstile. Cloudflare upstream failure returns `bad_gateway`; verification
   failure returns `forbidden`.
4. Apply separate request-abuse counters. These may protect parsing and verification resources,
   but they are not provider-send budget counters.
5. Apply the provider-send budget only after request, email, and bot verification succeed.
6. In one database transaction, invalidate prior active challenges for the email, create the new
   `login_challenge`, and create the encrypted `email_outbox` row.
7. Enqueue or make available the outbox delivery work and return the generic response.

Challenge rules:

- The response does not reveal whether the account exists.
- A new challenge invalidates every prior unconsumed challenge for the same normalized email.
- A challenge is usable only when it is not expired, not used, not invalidated, and below its
  attempt limit.
- Verification uses constant-time comparison of the OTP HMAC.
- A failed verification atomically increments `attempt_count`.
- Successful verification atomically claims the challenge. A conditional update or equivalent
  transaction must ensure that at most one concurrent request can claim a challenge.
- The database attempt limit is authoritative. Redis limits supplement it but do not replace it.
- Email/day and IP/minute verification limits are enforced in addition to the challenge limit.

### 5. Email outbox and payload protection

- `login_challenges.code_mac` remains `HMAC-SHA256(EMAIL_HMAC_KEY, challenge_id || code)`.
- The outbox payload contains the data required to deliver the OTP and is encrypted with an AEAD
  using a key derived from a separate injected `EMAIL_OUTBOX_ENCRYPTION_KEY` secret.
- Plaintext OTP values are never stored in `email_outbox`.
- An in-process worker claims pending rows with `FOR UPDATE SKIP LOCKED` or an equivalent
  concurrency-safe mechanism.
- The worker records attempts, exponential backoff, terminal failure, provider message ID, and
  `sent_at` transitions.
- A challenge has one outbox row. Multiple workers must not deliver the same row concurrently.
- Provider delivery failures are retried and do not consume client-facing OTP request budget.
- The request handler does not launch an untracked fire-and-forget Brevo goroutine.

### 6. Sessions, onboarding, logout, and school switching

Session creation and validation:

- Session tokens are opaque 256-bit values. Only SHA-256(token) is stored.
- New users receive a temporary session with the configured short expiry.
- Existing users receive a full session with the configured 30-day expiry.
- A session is valid only when it is unexpired, not revoked, and its user, organization, active
  school, and active school membership are all active.

Onboarding is one transaction that:

- updates the organization and user;
- creates and links the school with the owner membership;
- sets the session's `active_school_id`;
- revokes the temporary session being upgraded;
- creates a replacement full session with a 30-day expiry;
- rotates the session token after privilege elevation.

The replacement full-session token is delivered in the session cookie. Other temporary sessions for
the same user are revoked so onboarding cannot be bypassed through a parallel browser session.
Retrying onboarding is safe and produces no duplicate school.

Logout:

- Revokes only the current session in the database.
- Clears the session and onboarding cookies.
- Remains idempotent when no valid session exists.
- Does not revoke other device sessions, consistent with ADR-0025.

School switching:

- A multi-school user selects a school through an explicit session-scoped action.
- The action verifies that the user has active membership in the requested school and that the
  school is active in the user's organization.
- Only the selected school may become `active_school_id`.
- Normal education CRUD resolves school scope from the session, not from frontend-supplied IDs,
  consistent with ADR-0028.

### 7. Rate limiting

- Each tier and identifier uses an independent Redis key. Examples:
  - `rl:otp_request:email:{email_hash}`
  - `rl:otp_request:ip:{ip}`
  - `rl:otp_request:send_budget:general`
  - `rl:otp_request:send_budget:reserved`
  - `rl:otp_verify:challenge:{challenge_id}`
  - `rl:otp_verify:email:{email_hash}`
  - `rl:otp_verify:ip:{ip}`
  - `rl:onboard:user:{user_id}`
  - `rl:onboard:ip:{ip}`
  - `rl:session:user:{user_id}`
  - `rl:session:ip:{ip}`
  - `rl:global:user:{user_id}`
  - `rl:global:ip:{ip}`
- A global request never consumes an endpoint-specific allowance, and endpoint-specific traffic
  never consumes the global allowance.
- Redis keys contain no raw email address or other PII. Email identifiers use a keyed HMAC.
- The configured Redis timeout is enforced.
- `shadow` mode records the decision but does not deny the request. `enforce` mode applies it.
- Fail-closed tiers use the documented in-process fallback when Redis is unavailable; fail-open
  tiers allow traffic and increment the corresponding fail-open metric.
- `Retry-After` is the time until the oldest blocking entry expires, not the full window length.
- OTP provider-send budget is consumed only by requests that pass request validation and bot
  verification. Separate abuse counters protect earlier stages.

ADR-0029 and SPEC-016 define the tiers and configuration values. Their old defaults are deployment
baselines only; the variables still must be supplied through the environment.

### 8. Bot defense

- Bot defense receives its Redis dependency through constructor injection. No nil Redis client or
  untyped no-op setter is permitted.
- Redis failure produces the canonical intended error and never a recovered panic.
- Turnstile success reflects the verifier result, not merely verifier presence.
- Honeypot input is bound from the request into the defense layer; the intended field is not
  hidden with `json:"-"`.
- The global send-budget utilization used by risk scoring comes from the real budget state.
- Dwell thresholds and other risk thresholds come from validated configuration, not duplicated
  constants.
- PoW challenges are bound to action, normalized-email HMAC, client subnet, and expiry, and are
  single-use.
- Bot-defense errors use the canonical error envelope.

A bot-defense control is not documented as active until its implementation and regression tests
exist. Incomplete controls are completed or removed as part of remediation.

### 9. Authorization and tenant isolation

- Every protected request revalidates the current user, organization, school, and membership
  status. Revocation and suspension take effect on the next request.
- School reads and mutations enforce active membership consistently.
- The session's organization scope is applied to organization, school, and session queries where
  practical.
- Role enforcement remains deferred under ADR-0019. This is an explicit MVP limitation, not a
  claim of production-grade RBAC.
- New and changed foreign keys preserve tenant and same-school relationships. Independent foreign
  keys must not permit resources from different organizations or schools to be linked.
- Handlers call services, not stores. Services own authorization and transaction boundaries and
  do not expose public store accessors.

### 10. Education configuration, seeding, and deployment

- School configuration reads and writes are scoped by `school_id` and the relevant parent ID, such
  as `academic_year_id`.
- Missing grading scale or grading bands return a canonical not-found or validation error; they
  never cause a nil dereference.
- Every global and per-school seed row uses a deterministic key and a conflict-safe upsert.
- Global rows whose nullable scope is part of uniqueness use an appropriate partial unique index
  or `UNIQUE NULLS NOT DISTINCT` constraint.
- Running global seeding or `SeedSchoolConfig` twice does not change row counts.
- Concurrent startup replicas do not duplicate reference data.
- Migrations and seed assets are embedded in the Go binary or otherwise included in the production
  artifact. The API does not depend on a working directory or untracked runtime files.
- If startup seeding remains enabled, it is bounded by a startup timeout and safe under
  concurrent replicas.

ADR-0020 defines the education configuration model and seeding strategy.

### 11. API inventory and school routes

- Registered routes and OpenAPI paths use the same paths.
- Education school routes are under `/api/v1/education/schools/...`.
- Swagger annotations and generated frontend types are regenerated after route changes.
- Health, readiness, and metrics endpoints are included in the internal API inventory even when
  they are not public frontend endpoints.

### 12. Privacy and identity normalization

- One shared platform function canonicalizes email identity.
- Canonical identity is Unicode NFC normalization, trimming surrounding whitespace, and lowercasing.
- Provider-specific `+tag` removal is not part of canonical identity because it can merge distinct
  mailbox identities.
- Database identities, rate-limit identities, returning-user markers, and privacy-safe hashes all
  use the same canonical identity.
- Ordinary logs and Redis keys never contain raw email addresses, OTP codes, or raw session
  tokens.

### 13. Observability

- Components use the configured structured logger rather than the package-level default logger.
- Logs include request correlation and bounded context, and exclude PII and secrets.
- Metrics labels use route templates or bounded enums. Raw URLs, email addresses, IPs, user IDs,
  and challenge IDs are not labels.
- Each request is recorded exactly once in request metrics and request logs.
- Authentication outcomes, OTP failures, bot challenges, outbox outcomes, and budget utilization
  are recorded.
- `/livez` reports process liveness. `/readyz` reports dependency readiness and uses the canonical
  JSON error envelope on failure.

## Review finding mapping

| Finding | Normative section | Closure requirement |
|---|---|---|
| BACKEND-001 | 4 | Atomic challenge claim, invalidation, attempts, and verification limits with regression tests |
| BACKEND-002 | 4, 7 | Invalid or unverified requests do not consume provider-send budget |
| BACKEND-003 | 8 | Constructor-injected Redis and no panic on dependency failure |
| BACKEND-004 | 10 | Production artifact contains migrations and seed assets |
| BACKEND-005 | 6 | Transactional onboarding, active school, expiry, and token rotation |
| BACKEND-006 | 10 | Global and school seeds are idempotent and concurrency-safe |
| BACKEND-007 | 10 | Missing grading configuration returns a canonical error |
| BACKEND-008 | 10 | Academic-term operations are scoped by school and year |
| BACKEND-009 | 6 | Logout revokes only the current session |
| BACKEND-010 | 5 | Encrypted outbox payload and durable worker with retries and idempotency |
| BACKEND-011 | 7 | Independent tier keys and fully wired timeout, mode, and fallback behavior |
| BACKEND-012 | 9 | Current user, organization, school, and membership state are revalidated |
| BACKEND-013 | 2 | Strict, fail-closed configuration validation |
| BACKEND-014 | 10 | Integration tests compile and exercise migrations and seeds |
| BACKEND-015 | 9 | Handler to service to store boundaries and sqlc-generated queries |
| BACKEND-016 | 3 | Validation, body limits, timeouts, and pagination |
| BACKEND-017 | 1 | One canonical error envelope enforced centrally |
| BACKEND-018 | 11 | Runtime routes, OpenAPI paths, and generated types agree |
| BACKEND-019 | 12 | No raw PII in logs or Redis keys |
| BACKEND-020 | 13 | Complete bounded metrics, structured logging, and health endpoints |
| BACKEND-021 | 9 | Tenant and same-school foreign-key guarantees |
| BACKEND-022 | 8 | Bot controls are complete or removed and accurately documented |
| BACKEND-023 | 12 | One canonical email-normalization function |
| BACKEND-024 | Repository quality gate | Backend is gofmt-clean and formatting is enforced |

## Documentation alignment requirements

Before the corresponding implementation PR is merged:

- Update affected specs and ADRs so they no longer contradict this contract.
- Mark operational documentation as current-state or target-state explicitly.
- Mark superseded documents with their replacement and retain them for history.
- Do not mark a review finding closed in this document. Update status only in the review after the
  implementation and required tests pass.
- Regenerate Swagger and frontend API types when endpoint paths or response types change.

## Links

- Review: `docs/reviews/backend-implementation-review.md`
- Error contract: `.pi/skills/error-contract/SKILL.md`
- Authentication architecture: `docs/adr/0001-authentication-architecture.md`
- Session management: `docs/adr/0003-session-management.md`
- Email outbox: `docs/adr/0004-email-outbox-delivery.md`
- Multi-tenancy: `docs/adr/0002-multi-tenancy-model.md`
- RBAC: `docs/adr/0019-rbac-authorization.md`
- Education migrations and seeding: `docs/adr/0020-education-configuration-migrations-seeding.md`
- Observability: `docs/adr/0022-observability.md`
- Session concurrency: `docs/adr/0025-session-concurrency.md`
- Session-scoped school resolution: `docs/adr/0028-school-id-resolved-from-session.md`
- Rate limiting: `docs/adr/0029-rate-limiting-and-abuse-resistance.md`
