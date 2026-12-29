# ADR-0046: Academic Years and Terms Management

## Metadata

| Field | Value |
|-------|-------|
| id | ADR-0046 |
| title | Academic Years and Terms Management |
| status | proposed |
| date | 2026-12-29 |
| author | engineering |
| deciders | backend, frontend |
| relates_to | ADR-0007, ADR-0011, SPEC-044 |

## Status

proposed

## Context

Academic years and terms define the temporal structure of school operations. Backend `years` and `terms` packages already exist with routes registered under `/api/v1/academic-years` and `/api/v1/terms`, but there is no explicit lock state, no current-term resolution, and no `term_id` on `attendance_record`.

Key forces:
- A school needs one active academic year at a time; activating one deactivates others (SPEC-044 rule 1).
- Terms belong to one academic year; term dates must fall within the parent year bounds; no overlapping terms (SPEC-044 rules 2, 3, 6).
- The active year drives assessments and attendance context (SPEC-044 rule 5).
- Schools need to prepare future terms in advance (e.g. in December, set up January next year) without affecting the current term.
- Once a period is locked, it must be read-only: no create/update on locked years or terms.
- Locking is an explicit admin action; unlocking is allowed but discouraged (audit trail + confirmation).
- Backend resolves the current academic year and current term; the frontend never computes "now" locally.

## Goals and non-goals

| Goals | Non-goals |
|-------|-----------|
| One active academic year per school | Cross-border academic year equivalency |
| One active term per academic year | Automatic term promotion / rollover |
| Backend resolves current year and term | Age-based grade placement |
| `is_locked` explicit column on years and terms | Deleting academic years or terms |
| `term_id` on `attendance_record` | Archiving historical attendance data |
| 412 Precondition Failed on locked mutations | Complex term merging/splitting |

## Decision

1. **Schema additions**
   - `school_academic_years`: add `is_locked BOOLEAN NOT NULL DEFAULT FALSE`.
   - `school_academic_terms`: add `is_active BOOLEAN NOT NULL DEFAULT FALSE` and `is_locked BOOLEAN NOT NULL DEFAULT FALSE`.
   - Partial unique index: one active term per `(school_id, academic_year_id)` WHERE `is_active = TRUE`.
   - `attendance_records`: add `term_id UUID NOT NULL REFERENCES school_academic_terms(id)`.

2. **Backend resolves current state**
   - `GET /api/v1/academic-years/active` returns the single active year for the school (already exists; wire it).
   - New `GET /api/v1/terms/current` returns the active term within the active year (or the term whose date range contains today).
   - Frontend never computes current year/term locally.

3. **Lock / unlock lifecycle**
   - Lock is an explicit admin action: `PATCH /api/v1/academic-years/{yearId}/lock` and `PATCH /api/v1/terms/{termId}/lock`.
   - Unlock is allowed: `PATCH /api/v1/academic-years/{yearId}/unlock` and `PATCH /api/v1/terms/{termId}/unlock`.
   - Unlock is discouraged: UI requires explicit confirmation + reason; unlock events are logged for audit.

4. **Read-only enforcement (412)**
   - `PUT /api/v1/academic-years/{yearId}` → 412 `PERIOD_LOCKED` if `is_locked = true`.
   - `POST /api/v1/terms` → 412 if parent year `is_locked = true`.
   - `PUT /api/v1/terms/{termId}` → 412 if `is_locked = true`.

5. **`is_active` on terms**
   - Independent of `is_locked`. A term can be active and locked (historical current term) or inactive and unlocked (future term being prepared).
   - Enables preparing next year's terms while the current year is still active.

6. **Error contract**
   ```json
   {
     "code": "PERIOD_LOCKED",
     "message": "This academic period is locked and cannot be modified",
     "status": 412
   }
   ```

## Endpoint summary

| Method | Path | Purpose | Auth |
|--------|------|---------|------|
| GET | `/api/v1/academic-years/active` | Resolve current active year | RequireViewer |
| GET | `/api/v1/academic-years/{yearId}` | Get single year | RequireViewer |
| PATCH | `/api/v1/academic-years/{yearId}/lock` | Lock year | RequireAdmin |
| PATCH | `/api/v1/academic-years/{yearId}/unlock` | Unlock year (discouraged) | RequireAdmin |
| PUT | `/api/v1/academic-years/{yearId}` | Update year → 412 if locked | RequireAdmin |
| GET | `/api/v1/terms/current` | Resolve current term within active year | RequireViewer |
| GET | `/api/v1/terms/{termId}` | Get single term | RequireViewer |
| POST | `/api/v1/terms` | Create term → 412 if parent year locked | RequireAdmin |
| PUT | `/api/v1/terms/{termId}` | Update term → 412 if locked | RequireAdmin |
| PATCH | `/api/v1/terms/{termId}/lock` | Lock term | RequireAdmin |
| PATCH | `/api/v1/terms/{termId}/unlock` | Unlock term (discouraged) | RequireAdmin |

## Data model

### `school_academic_years` (existing + modified)

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | PK |
| school_id | UUID | NOT NULL | FK → schools.id |
| year_label | TEXT | NOT NULL | e.g. "2025" |
| start_date | DATE | NOT NULL | |
| end_date | DATE | NOT NULL | |
| is_active | BOOL | NOT NULL | Default false; one per school |
| is_locked | BOOL | NOT NULL | Default false; new |
| created_at | TIMESTAMPTZ | NOT NULL | |
| updated_at | TIMESTAMPTZ | NOT NULL | |

### `school_academic_terms` (existing + modified)

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | PK |
| school_id | UUID | NOT NULL | FK → schools.id |
| academic_year_id | UUID | NOT NULL | FK → school_academic_years.id |
| term_name | TEXT | NOT NULL | e.g. "Term 1" |
| start_date | DATE | NOT NULL | Within year bounds |
| end_date | DATE | NOT NULL | Within year bounds |
| sort_order | INT | NOT NULL | Unique within year |
| is_active | BOOL | NOT NULL | Default false; new; one per year |
| is_locked | BOOL | NOT NULL | Default false; new |
| created_at | TIMESTAMPTZ | NOT NULL | |

### `attendance_records` (existing + modified)

| Column | Type | Null | Notes |
|--------|------|------|-------|
| term_id | UUID | NOT NULL | New; FK → school_academic_terms.id |

## State machine

```text
Year/Term lifecycle:
   created (is_active=false, is_locked=false)
                 |
      activate   |   lock
                 v
           +----------+
           | active   |---+
           +----------+   |
                 |         |
        deactivate|         | unlock
                 v         |
           +----------+    |
           | inactive |----+
           +----------+

   locked state:
           +----------+
           | unlocked |--- lock --->| locked |
           +----------+             +----------+
                 ^                     |
                 | unlock (discouraged)| 412 on write
                 +---------------------+
```

## Sequence: resolving current year and term

```text
Browser                    Go API                    PostgreSQL
  |                          |                           |
  |-- GET /academic-years/active --->|--- SELECT active year --->|
  |                          |                           |
  |<-- active year ----------|                           |
  |                          |                           |
  |-- GET /terms/current -------->|--- SELECT active term in year --->|
  |                          |                           |
  |<-- current term ----------|                           |
```

## Sequence: mutating a locked period

```text
Admin  Browser     Go API   PostgreSQL
  |        |          |           |
  |--PUT /years/{id}-->|           |
  |        |--PUT ---->|-- is_locked?--->|
  |        |          |           |
  |        |<--412 ---|           |
  |<--412--|          |           |
```

## Alternatives considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| Derive lock state (active year = locked, past end_date = locked) | No extra column; automatic | Ambiguous; cannot lock an inactive year; no audit of intent | Rejected — explicit `is_locked` is clearer |
| No `is_active` on terms; derive current term by date only | Simpler schema | Cannot prepare future terms without affecting current term | Rejected — need to prepare next term in advance |
| 400 Bad Request on locked mutation | Simpler error handling | Semantically wrong; precondition failed is more precise | Rejected — 412 is correct for precondition failure |
| 403 Forbidden on locked mutation | Matches auth-style errors | Not an authorization issue; it's a state precondition | Rejected — 412 is correct |

## Consequences

### Positive

- Explicit lock state gives admins clear control over data immutability.
- `is_active` on terms allows preparing future terms (e.g. December → January) without touching the current term.
- `term_id` on attendance records makes attendance term-scoped and queryable.
- 412 Precondition Failed is semantically precise for state-based rejection.

### Negative

- Additional columns and indexes increase schema complexity.
- Lock/unlock adds two endpoints per resource.
- Unlock friction requires UI confirmation flows and audit logging.

### Neutral / Risks

- Unlock is allowed but discouraged; without strong audit logging, it is unclear who unlocked a period and why.
- `term_id` on `attendance_record` is NOT NULL; existing rows must be backfilled or the table must be empty.
- Current term resolution by date has gaps during breaks between terms (no term contains "today").
- Multiple API instances must coordinate active/lock toggles (single active per school/year constraints at DB level help).

## Rollout and testing plan

1. **Migration** — Add `is_locked` to years/terms; add `is_active` + `is_locked` to terms; add `term_id` to attendance_records; backfill `term_id` if table not empty.
2. **Unit tests** — Lock toggles 412 on write; one active term per year; unlock allowed; unlock logged.
3. **Integration tests** — `POST /terms` in locked year → 412; `PUT /term` locked → 412; `GET /active` and `GET /current` return correct rows; activating one year deactivates siblings.
4. **Frontend** — Build `/academic-years` and `/terms` pages following the AGENTS.md Detail Page Pattern; fetch current from `/active` and `/current`; disable edits when locked; admin lock/unlock with confirmation.

## Open questions

- What triggers a lock? Explicit admin action only, or also automatic lock when `end_date` passes?
- Does unlock require a reason field, and is it stored in an audit log table?
- During breaks between terms (no term contains today), what does `GET /terms/current` return? Null or the most recent term?
- Does `assessment` also need `term_id` (mirroring attendance)?

## Links

- Spec: `docs/specs/044-academic-years-terms.md`
- Education configuration: `docs/adr/0007-table-driven-education-configuration.md`
- Education scope: `docs/adr/0011-education-scope-constraints.md`
- Model glossary: `docs/specs/glossary.md`
- Backend years service: `backend/internal/years/service/service.go`
- Backend terms service: `backend/internal/terms/service/service.go`
