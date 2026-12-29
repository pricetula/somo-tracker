# ADR-0045: Bulk User Invitation Per School

## Metadata

| Field | Value |
|-------|-------|
| id | ADR-0045 |
| title | Bulk User Invitation Per School |
| status | proposed |
| date | 2026-12-29 |
| author | engineering |
| deciders | backend, frontend |
| relates_to | ADR-0004, ADR-0017, ADR-0019, ADR-0029 |

## Status

proposed

## Context

School administrators need to invite many users to exactly one school in a single action. Today `school_invites` supports single invites only (columns: `id`, `organization_id`, `school_id`, `email`, `first_name`, `last_name`, `invited_by`, `role`, `token`, `status`, `expires_at`, `accepted_at`, `created_at`).

Key forces:
- Each CSV upload targets exactly one school; an organization has many schools.
- The browser parses the CSV (Papa Parse) and validates it (zod); the file itself is never uploaded — only JSON rows are sent to the backend.
- The backend must never trust the browser and revalidates everything: pending invites, existing school membership, and whether the uploader may assign each role.
- Two-phase flow: `validate` then `confirm` with an idempotency key; confirm rechecks because data can change after validate.
- Partial success: valid rows proceed; invalid rows are reported with a reason.
- Email is sent via Brevo; delivery must be durable and retryable; invite status is kept separate from email delivery status.
- PostgreSQL is the source of truth; Redis + Asynq dispatches delivery work.

Related ADRs: ADR-0004 (email outbox), ADR-0017 (data protection / child privacy), ADR-0019 (RBAC authorization), ADR-0029 (rate limiting).

## Goals and non-goals

| Goals | Non-goals |
|-------|-----------|
| Invite many users to one school via CSV preview in the browser | Storing or uploading the CSV file to any backend |
| Client-side dedupe, trim/lowercase email, editable conflict preview | Inviting to multiple schools in one upload |
| Server-side revalidation of every row before writing | Bulk accept flow on the invited user's side |
| Partial success: valid rows proceed, invalid rows reported with reason | Changing roles of existing school members |
| Idempotent confirm (idempotency key); confirm rechecks state | Brevo template or sender setup |
| Durable email delivery with retries; no lost or duplicate invites | Inviting users who already exist in another school |

## Decision

1. **Browser flow (Next.js + shadcn/ui)**
   - Papa Parse parses the CSV client-side; zod validates each row.
   - Require `email`, `first_name`, `last_name`, `role`; trim and lowercase emails; drop identical duplicates (show count).
   - Render an editable preview; same-email conflicts must be resolved by the admin before submit.
   - Submit is blocked until rows are fixed or excluded.
   - Only JSON rows are sent to the backend; no file is ever uploaded.

2. **Backend validation (Go)**
   - Repeat all browser validation on the server.
   - For each row: check pending invites for that school/email, existing school membership, and whether the uploader may assign the requested role (RBAC).
   - Never trust client-computed dedupe or filtering.

3. **Endpoints**
   - `POST /api/v1/schools/{school_id}/invites/validate` — returns per-row conflicts/errors; no writes.
   - `POST /api/v1/schools/{school_id}/invites/confirm` — accepts rows + idempotency key; rechecks everything; writes invites + outbox in one transaction.

4. **Partial success**
   - Valid rows proceed to invite creation; invalid rows are reported with a machine-readable reason and a user message. Confirm accepts a mix of valid/invalid rows.

5. **Schema**
   - Partial unique index: `UNIQUE (school_id, lower(email)) WHERE status = 'pending'`.
   - Mark expired invites before re-inviting the same school/email.
   - Composite FK: `(school_id, organization_id)` references `schools(id, organization_id)`.
   - `invited_by` must NOT cascade delete (set NULL or restrict).
   - Add columns: `import_id` (FK to import_jobs, nullable), `updated_at`, `token_version`.
   - Store only a token hash; raw token derived client-side/backend by HMAC from invite ID + version (raw token never persisted).

6. **New tables**
   - `import_jobs` — one row per confirm, owned by school + uploader.
   - `import_row_results` — one row per invited row: status, reason, invite_id.
   - `email_outbox` — chunk-scoped: `chunk_id`, `attempts`, `next_attempt_at`, `last_error`, `brevo_message_id`, `delivery_status`.

7. **Write path**
   - Invites and outbox rows written in a single PostgreSQL transaction.
   - A dispatcher enqueues delivery work in Redis via Asynq; PostgreSQL remains the source of truth.

8. **Delivery**
   - Send in chunks of 100 using Brevo `messageVersions`.
   - Each chunk has a stored UUID `idempotencyKey` and a fixed recipient list.
   - Brevo idempotency keys are retained for ~30 minutes (UNVERIFIED against current Brevo docs — see open questions).
   - Automatic retries (~5, exponential backoff with jitter) stay inside that window.
   - Unknown outcomes after the window are checked against Brevo logs or webhooks before resending.
   - Permanent errors are not retried.

9. **Webhooks**
   - Brevo webhooks update `email_outbox.delivery_status` (`delivered`, `bounced`, `blocked`).

## Architecture diagram

```text
                           Browser (Next.js + shadcn/ui)
                                    |
                                    | CSV parse (Papa Parse) + zod
                                    | JSON rows only (no file)
                                    v
                              +-------------+
                              |   BFF API   |  Next.js route (/api/...)
                              +-------------+
                                    | proxies to /api/v1 + session cookie
                                    v
                              +-------------+
                              |   Go API    |  Fiber backend
                              +-------------+
              validate           |            confirm
              (no writes)        |     (1 txn: invites + outbox)
        +------------------------+------------------------+
        |                                                |
   +----v----+                                      +-----v----+
   |PostgreSQL|                                      |PostgreSQL|
   +----+----+                                      +-----+----+
        |                                                |
        |                                                | enqueue
        |                                        +-------v-------+
        |                                        | Redis + Asynq |
        |                                        +-------+-------+
        |                                                | dispatch
        |                                        +-------v-------+
        |                                        |  Asynq worker |
        |                                        | (in Go API)   |
        |                                        +-------+-------+
        |                                                | Brevo API
        |                                        +-------v-------+ chunks of 100
        |                                        |    Brevo    | idempotencyKey
        |                                        +-------+-------+
        |                                       (30 min retention, unverified)
        |                                                |
        |                                        +-------v-------+
        +--------------------------------------->| Brevo webhooks|
                                                 | delivery status|
                                                 +---------------+
```

## Sequence diagram

```text
Admin    Browser                    Go API            PostgreSQL
  |       |                                   |                   |
  |--CSV->|                                   |                   |
  |       |-- Papa Parse + zod validate       |                   |
  |       |-- dedupe, trim/lower email        |                   |
  |       |-- editable conflict preview       |                   |
  |<-preview|                                 |                   |
  |--fix--->|-- recheck until clean           |                   |
  |       |                                   |                   |
  |--submit>|                                   |                   |
  |       |------ POST /validate (rows) ----->|--- DB checks ---->|
  |       |<----- conflicts / per-row errors --|                   |
  |<-review-|                                   |                   |
  |--confirm(idempotency key)->|               |                   |
  |       |------ POST /confirm -------------->|-- invites + outbox|
  |       |<----- import id + per-row results --| (one transaction)|
  |       |                                   |                   |
  |       |                                   | enqueue Asynq job |
  |       |                                   |      in Redis     |
  |       |                                   |                   |
  |       |                                   | worker reads outbox|
  |       |                                   |---- Brevo (chunks)|
  |       |                                   |<-- Brevo response|
  |       |                                   |                   |
  |       |<--------------------------------- Brevo webhooks ------|
  |       |             delivery_status updates                   |
```

## Invite states (separate from delivery status)

```text
        created
          |
          v
    +-----------+
    |  pending  |----------------+
    +-----------+                |
          |                      |
   accept |                      | expire (mark expired before re-invite)
          v                      v
    +-----------+         +------------+
    | accepted  |         |  expired   |
    +-----------+         +------------+

Revoked / cancelled rows move to a terminal `revoked` state (open question:
exact invite_status values — see open questions).
```

## Delivery states (separate from invite status)

```text
       queued
          |
          v
      sending ----------------------------+
        |                                 |
        | accept                          | transient failure
queued --> sending --> accepted --> delivered
              |            |
              |            +--> bounced / blocked
              +--> retrying --> sending
              +--> failed (manual retry)
```

## Entity relationships

```text
organizations 1 -----< N schools
schools 1 -----< N school_invites
schools 1 -----< N import_jobs
schools 1 -----< N email_outbox (chunk scoped)
import_jobs 1 -----< N import_row_results
import_row_results N -----1 school_invites (nullable)
school_invites N -----1 email_outbox (nullable, via chunk)

Columns of note:
  school_invites: (school_id, organization_id) -> schools(id, organization_id)
  school_invites.invited_by: FK to users, ON DELETE RESTRICT (no cascade)
  email_outbox.chunk_id: UUID idempotency key per chunk
```

## Data model

### `school_invites` (existing, modified)

```sql
ALTER TABLE school_invites
  ADD COLUMN import_id UUID NULL REFERENCES import_jobs(id),
  ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  ADD COLUMN token_version INT NOT NULL DEFAULT 1;

-- token column becomes a hash only; raw token never stored
ALTER TABLE school_invites
  ALTER COLUMN token TYPE VARCHAR NOT NULL;

-- partial unique index: one pending invite per school + email
CREATE UNIQUE INDEX uq_school_invites_pending_school_email
  ON school_invites (school_id, lower(email))
  WHERE status = 'pending';

-- composite FK: school belongs to the inviter's organization
ALTER TABLE school_invites
  ADD CONSTRAINT fk_school_invites_school_org
  FOREIGN KEY (school_id, organization_id)
  REFERENCES schools (id, organization_id);

-- invited_by must not cascade delete
ALTER TABLE school_invites
  DROP CONSTRAINT IF EXISTS fk_school_invites_invited_by_cascade;
ALTER TABLE school_invites
  ADD CONSTRAINT fk_school_invites_invited_by
  FOREIGN KEY (invited_by) REFERENCES users(id)
  ON DELETE RESTRICT;
```

### `import_jobs`

| Column | Type | Notes |
|--------|------|-------|
| id | UUID PK | generated |
| school_id | UUID FK | target school |
| organization_id | UUID | denormalized for scoping; composite FK with school_id |
| invited_by | UUID FK | uploader; ON DELETE RESTRICT |
| status | VARCHAR | queued / completed / failed / partial |
| total_rows | INT | |
| accepted_rows | INT | |
| rejected_rows | INT | |
| created_at | TIMESTAMPTZ | |
| completed_at | TIMESTAMPTZ | NULL |

### `import_row_results`

| Column | Type | Notes |
|--------|------|-------|
| id | UUID PK | |
| import_job_id | UUID FK | |
| email | VARCHAR | normalized (lowercase, trimmed) |
| first_name | VARCHAR | |
| last_name | VARCHAR | |
| role | VARCHAR | |
| status | VARCHAR | invited / skipped / error |
| reason | VARCHAR | machine-readable reason |
| invite_id | UUID FK | NULL when not invited |
| created_at | TIMESTAMPTZ | |

### `email_outbox` (chunk scoped)

| Column | Type | Notes |
|--------|------|-------|
| id | UUID PK | |
| chunk_id | UUID | idempotency key sent to Brevo |
| school_id | UUID | |
| invite_ids | UUID[] | invites in this chunk |
| recipient_count | INT | <= 100 |
| attempts | INT | |
| next_attempt_at | TIMESTAMPTZ | |
| last_error | TEXT | |
| brevo_message_id | VARCHAR | from Brevo response |
| delivery_status | VARCHAR | queued / sending / accepted / delivered / bounced / blocked / failed |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | |

## API contracts

### POST /api/v1/schools/{school_id}/invites/validate

Request:
```json
{
  "rows": [
    { "email": "  ALICE.Example@School.edu ", "first_name": "Alice", "last_name": "Example", "role": "teacher" }
  ]
}
```

Response (200):
```json
{
  "valid": [
    { "row": 1, "email": "alice.example@school.edu", "first_name": "Alice", "last_name": "Example", "role": "teacher" }
  ],
  "conflicts": [
    { "row": 2, "email": "bob@school.edu", "reason": "pending_invite_exists", "user_message": "An invitation is already pending for this email" }
  ],
  "errors": [
    { "row": 3, "email": "bad", "reason": "invalid_email", "user_message": "Enter a valid email address" }
  ]
}
```

### POST /api/v1/schools/{school_id}/invites/confirm

Request:
```json
{
  "idempotency_key": "uuid-v4",
  "rows": [
    { "email": "alice.example@school.edu", "first_name": "Alice", "last_name": "Example", "role": "teacher" }
  ]
}
```

Response (200 / 207 for partial success):
```json
{
  "import_id": "uuid-v4",
  "results": [
    { "row": 1, "status": "invited", "invite_id": "uuid-v4" },
    { "row": 2, "status": "skipped", "reason": "already_member_of_school" },
    { "row": 3, "status": "error", "reason": "role_not_assignable" }
  ]
}
```

Repeat confirm with the same idempotency key returns the same result without re-writing.

## Uniqueness rules at each layer

| Layer | Rule | Enforcement |
|-------|------|-------------|
| Browser | Drop identical duplicate rows (normalized email + name + role); show dedupe count | Papa Parse + zod + client state |
| Browser | Same-email conflicts must be resolved in editable preview before submit | UI blocks submit |
| API validate | Re-run zod validation; check pending invite; existing school membership; role assignability | Go handlers |
| API confirm | Idempotency key: repeat confirm returns cached result, no duplicate writes | Idempotency store (Redis/DB) |
| DB | One pending invite per (school_id, lower(email)) | Partial unique index |
| DB | school_id + organization_id must reference a valid school | Composite FK |
| DB | invited_by deletion is restricted | ON DELETE RESTRICT |
| Brevo | IdempotencyKey per chunk (~30 min retention — UNVERIFIED) | Stored UUID per chunk; retries within window |

## Error catalogue

| Code | Cause | User message | Retryable? |
|------|-------|--------------|------------|
| `invalid_email` | Email fails validation | Enter a valid email address | No (fix row) |
| `missing_required_field` | email/first_name/last_name/role empty | All fields are required | No (fix row) |
| `duplicate_row` | Identical row already in upload | Duplicate row removed | N/A (auto-handled) |
| `same_email_conflict` | Two rows target same email | Resolve conflict for this email | No (fix row) |
| `pending_invite_exists` | Pending invite already exists for school+email | An invitation is already pending | Yes (after expiry/revoke) |
| `already_member` | Email is already a member of this school | User is already a member of this school | No |
| `role_not_assignable` | Uploader may not assign this role | You cannot invite users with this role | No |
| `school_not_found` | school_id invalid | School not found | No |
| `not_authorized` | Uploader not admin of school/organization | You cannot invite users to this school | No |
| `idempotency_key_reused` | Confirm key reused with different rows | Request already processed | No |
| `brevo_transient` | Brevo temporary failure / timeout | We'll retry sending | Yes (Asynq backoff) |
| `brevo_permanent` | Brevo permanent rejection (bounced/blocked domain) | Email could not be delivered | No |
| `db_conflict` | Partial unique index violation on confirm | Invite state changed; please retry | Yes (re-validate then confirm) |

## Retry and failure recovery

Crash points and recovery:

| Step | Failure / crash | Recovery |
|------|-----------------|----------|
| Browser parse/validate | Browser crashes before submit | No server state; user re-uploads CSV; nothing written |
| Validate endpoint | Go API crashes mid-validate | No writes; client retries validate; idempotent, safe |
| Confirm endpoint | Crash before transaction commit | Nothing written; client retries confirm with same idempotency key |
| Confirm endpoint | Crash after commit, before response | Writes durable; retry with same idempotency key returns same result |
| Asynq enqueue | Redis down at enqueue | Confirm fails fast; user retried later when Redis recovers |
| Asynq worker | Worker crashes mid-chunk | Asynq retries with exponential backoff; outbox row tracks attempts |
| Brevo call | Transient error/timeout | Retry ~5x exponential backoff with jitter within 30-min idempotency window |
| Brevo call | Permanent error | Mark outbox `failed`; no retry; alert for manual review |
| Unknown outcome | No clear success/failure after window | Check Brevo logs/webhooks before resending |
| Webhook missing | Brevo webhook never arrives | Periodic reconciliation job queries Brevo for message status |

## Security and privacy

- Emails are PII; never log raw invite tokens; store only token hashes.
- Raw token derived via HMAC from invite ID + version; never persisted.
- The CSV file never leaves the browser; only normalized JSON rows traverse the network.
- RBAC: uploader must be authorized to invite to the school and to assign each role (ADR-0019).
- Rate limiting applies to validate/confirm endpoints (ADR-0029) to prevent bulk-abuse.
- Brevo is a subprocesser of personal data; confirm data-processing agreement covers school invites.
- Brevo webhooks must be signature-verified before updating delivery status.
- `invited_by` ON DELETE RESTRICT preserves audit trail when a staff account is removed.

## Observability

- Metrics: import jobs created/completed/failed; rows invited vs skipped vs errored; outbox lag (oldest pending chunk); Asynq queue depth; Brevo request latency/error rate; webhook delivery lag.
- Logs: import_id correlated across validate/confirm/outbox rows; per-row reasons logged at info level.
- Alerts: confirm failure spike; outbox stuck > N minutes; Brevo permanent-error rate spike; webhook latency > threshold.
- Tracing: trace id passed from browser through BFF to Go API, DB, Redis, and worker.

## Alternatives considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| Upload CSV to backend; backend parses | Single validation location | File storage needed; slower feedback; virus/scan concerns | Rejected — browser parse gives instant preview; no file at rest |
| Single endpoint (validate + confirm) | Simpler API | No editable preview/fix loop; harder partial success | Rejected — two-phase supports conflict resolution |
| Send email synchronously in confirm handler | Simplest flow | Blocks response; no retry on Brevo failure | Rejected — outbox + Asynq decouples delivery |
| Separate worker service | Independent scaling | Extra infra to deploy/monitor | In-process Asynq worker sufficient (see ADR-0030) |
| Store raw token in DB | Simpler token delivery | Token exposure if DB leaked | Rejected — hash only; HMAC derivation |
| Unique index without partial WHERE clause | Simpler index | Blocks re-invite after expiry/revocation | Rejected — partial index on `status='pending'` only |
| Brevo single-message API per recipient | No chunking logic | Poor throughput for large lists | Chunks of 100 with messageVersions |

## Consequences and risks

### Positive

- Fast, interactive client-side preview with conflict resolution.
- Server-side revalidation prevents bypassing browser checks.
- Partial success maximizes useful invites per upload.
- Idempotent confirm makes retries safe.
- Outbox + Asynq gives durable retryable delivery without blocking the request.

### Negative

- Two endpoints and per-row result handling increase client and server complexity.
- Schema changes (token_version, token hash) require migration and token rotation care.
- Asynq worker shares resources with the API; delivery load competes with request handling.

### Neutral / Risks

- Brevo 30-minute idempotency key retention is UNVERIFIED against current docs; if shorter, retries may exceed the window.
- Multiple API instances polling Asynq require Redis-side atomic claims (Asynq handles this).
- Partial success can confuse users; UI must clearly show which rows succeeded and why others failed.
- Token version rotation invalidates outstanding raw tokens (invite links in flight).

## Rollout and testing plan

1. **Feature flag** behind `invites_bulk_enabled`; off by default.
2. **Unit tests**: validation logic, dedupe, role authorization, idempotency.
3. **Integration tests** (testcontainers, PostgreSQL 18, Redis 7): validate → confirm → outbox → worker → Brevo stub; conflict scenarios; partial success.
4. **Contract tests**: API request/response shapes match this ADR; regenerate swagger + frontend types (`make generate-swag`, `make generate-frontend-types`, `make generate-check`).
5. **Load test**: maximum rows per upload (value TBD — open question).
6. **Canary rollout**: enable for a small set of schools; monitor outbox lag and Brevo error rate.
7. **Run before/after changes**: `cd backend && go test ./...` and startup integration test (`TestStartup_AppCreatesSuccessfully`); `cd frontend && pnpm typecheck`.

## Open questions

- Allowed roles for bulk invite (teacher, guardian, admin, …)? Not decided.
- Maximum rows per upload? Not decided.
- Invite expiry (expires_at) value? Not decided.
- Exact `invite_status` values and terminal states (pending, accepted, expired, revoked)? Not decided.
- How do existing users accept? How do users in several schools accept? Not decided.
- Brevo `messageVersions` idempotency key retention (30 min claim) — verify against current Brevo docs or mark unverified.
- Does re-inviting an expired email update the existing row or insert a new row?
- Maximum chunk size: 100 fixed or configurable?

## Links

- Spec: TBD (bulk invite spec)
- Email outbox: `docs/adr/0004-email-outbox-delivery.md`
- Async seeding pattern: `docs/adr/0030-async-per-school-seeding.md`
- RBAC: `docs/adr/0019-rbac-authorization.md`
- Data protection: `docs/adr/0017-data-protection-child-privacy.md`
- Rate limiting: `docs/adr/0029-rate-limiting-and-abuse-resistance.md`
- Existing table: `school_invites` (backend migrations)
