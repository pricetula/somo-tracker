# ADR-0030: Async Per-School Seeding via Transactional Outbox

## Metadata

| Field | Value |
|-------|-------|
| id | ADR-0030 |
| title | Async Per-School Seeding via Transactional Outbox |
| status | accepted |
| date | 2026-11-25 |
| author | engineering |
| deciders | backend |
| relates_to | ADR-0004, ADR-0020, SPEC-006, SPEC-019 |

## Status

accepted

## Context

When a school is created (`CreateSchool` / `CreateSchoolWithTx`), the schools service previously called `SeedSchoolConfig` synchronously inside the same request. This performed multiple synchronous write steps (grade years, subjects, grading scales, grading bands, and historically streams, classes, academic years, academic terms) before returning to the client.

Problems with the synchronous approach:
- The create-school request latency is dominated by seeding writes, even though the client does not need them immediately.
- Seeding failures cause the entire school creation to fail and roll back, even though the school row itself was successfully inserted.
- Streams, classes, academic years, and academic terms are **not** seeded automatically — they are admin-configured via progressive onboarding on the frontend. Seeding them synchronously was incorrect and created rows the frontend then expects to be empty/unset.

Per ADR-0020, per-school seed data is idempotent and conflict-safe, but running it inline in the request path couples request latency to seeding throughput.

## Decision

Adopt a **transactional outbox pattern** for per-school seeding:

1. **New outbox table**: `school_seeding_outbox` with columns `id`, `school_id`, `education_system_id`, `status` ('pending'/'sent'/'failed'), `attempts`, `next_attempt_at`, `created_at`, `updated_at`. Migration `00000000000017_school_seeding_outbox.sql`.

2. **Write path**: `CreateSchool` / `CreateSchoolWithTx` insert the school row **and** a `school_seeding_outbox` row (status='pending') in a single database transaction, then return immediately. No synchronous seeding calls.

3. **Processing**: A new `SchoolSeeder` worker (in-process goroutine, same Go process as the API) polls `school_seeding_outbox` using `SELECT ... FOR UPDATE SKIP LOCKED`, claims pending rows where `next_attempt_at <= NOW()`, and:
   - Seeds only `grade_years`, `school_subjects`, `school_grading_scales`, `school_grading_bands`.
   - Skips entirely (marks sent) when `education_system_id` is NULL.
   - Treats missing default grading scale (`sql.ErrNoRows`) as "no grading scale to copy", not an error.
   - On success, marks the row 'sent'; on failure, increments `attempts`, sets `next_attempt_at` with exponential backoff, and after max 5 attempts marks 'failed'.
   - All writes use `ON CONFLICT` upserts for idempotency.

4. **CurriculumReader abstraction**: The `SchoolSeeder` depends on a `CurriculumReader` interface (defined in the `schools` package) rather than importing `systems/service` directly. An adapter in the `schools` package wraps the systems service and maps its store-generated types into `schools`-local DTOs (`Level`, `Subject`, `GradingScale`, `GradingBand`). This keeps the `schools` package free of circular or heavy cross-package imports.

5. **App wiring**: `SchoolSeeder` is constructed at composition root in `app.go`, started with `go schoolSeeder.Start(ctx)` alongside the existing email outbox worker, and stopped via `schoolSeeder.Stop()` during shutdown.

6. **Removed**: `SeedSchoolConfig` / `SeedSchoolConfigWithTx` methods are deleted from the schools service and `ServiceInterface`. The `yearsSvc` / `termsSvc` dependencies are removed from `Service` and `New(...)`. The `systemsSvc` dependency is removed if no longer referenced by remaining methods (e.g. `GetSchoolConfig`).

A separate outbox is required because the existing `internal/platform/outbox` worker is tightly coupled to Brevo + encrypted OTP payloads in `email_outbox` and cannot be reused. The email outbox worker is not modified.

## Alternatives Considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| Keep synchronous `SeedSchoolConfig` in `CreateSchool` | Simplest, no new infra | Blocks create-school response on seeding; seeding failures roll back school creation; incorrectly seeds streams/classes/years/terms | Rejected — latency and correctness issues |
| Separate worker service | Isolates seeding load, independent scaling | Additional deploy/operate complexity | In-process goroutine sufficient; shares DB for locking |
| Reuse existing `email_outbox` worker | No new table or worker | Worker is coupled to Brevo + encrypted OTP payloads; cannot be reused for school seeding | Rejected — ADR-0004 worker is domain-specific |
| Synchronous seeding but only for grade_years/subjects/scales/bands | Reduces work vs old approach | Still blocks request; seeding failures still roll back school creation | Rejected — async outbox is strictly better |

## Consequences

### Positive

- `CreateSchool` returns immediately; seeding is decoupled and non-blocking.
- Seeding failures do not roll back school creation; the outbox row is retried independently.
- Streams, classes, academic years, and academic terms remain empty until the frontend onboarding configures them.
- `SELECT ... FOR UPDATE SKIP LOCKED` allows multiple API instances to run the seeder without double-processing.
- Idempotent upserts mean re-processing a row produces no duplicates.

### Negative

- In-process seeder shares resources with API; seeding load competes with request handling (acceptable for current scale).
- Seeding is eventually consistent: a newly created school is not immediately usable until the seeder processes the outbox row (typically within 2s poll interval).
- No dead-letter queue beyond `status='failed'`; persistently failing schools require manual inspection.

### Neutral / Risks

- School creation succeeds even if seeding later fails permanently; the school exists but lacks grade years/subjects/grading config. Frontend must handle incomplete config gracefully.
- The seeder poll interval (2s) and backoff (10s → 10min) are tuning parameters; adjust based on observed seeding latency.

## Links

- Migration: `backend/migrations/00000000000017_school_seeding_outbox.sql`
- Queries: `backend/internal/schools/store/queries/schools.sql`
- Store: `backend/internal/schools/store/store.go`, `store_interface.go`
- Seeder: `backend/internal/schools/seeder.go`
- Service: `backend/internal/schools/service/service.go`
- App wiring: `backend/internal/app/app.go`
- Parent ADR: `docs/adr/0020-education-configuration-migrations-seeding.md`
- Email outbox ADR: `docs/adr/0004-email-outbox-delivery.md`
