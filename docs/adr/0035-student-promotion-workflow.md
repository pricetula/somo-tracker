# ADR-0035: Student Promotion & Year-End Workflow

## Metadata

| Field | Value |
|-------|-------|
| id | ADR-0035 |
| title | Student Promotion & Year-End Workflow |
| status | proposed |
| date | 2026-12-22 |
| author | product, backend |
| deciders | product, backend, frontend |
| relates_to | SPEC-041, SPEC-043, SPEC-044, ADR-0002, ADR-0010 |

## Status

proposed

## Context

Somotracker has no formal end-of-year promotion or progression workflow. Schools cannot:

- Close an academic year and promote students to the next grade level.
- Handle student retention (repeat a year).
- Manage student transfers between schools.
- Create enrollments for the new academic year in bulk.

Without this, schools must manually create enrollments each year and have no audit trail of
promotion decisions. This is a core operational process for every school management system.

## Decision

Adopt a student promotion and year-end workflow module:

### New Tables

**`academic_year_close`** — Records when an academic year is closed for a school.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools(id)` |
| academic_year_id | UUID | References `academic_years(id)` |
| status | TEXT | `open`, `closing`, `closed` |
| closed_by | UUID | References `users(id)` |
| closed_at | TIMESTAMPTZ | |
| promotion_applied | BOOL | Whether promotion has been applied |

**`student_promotions`** — Records individual promotion decisions.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools(id)` |
| student_id | UUID | References `students(id)` |
| from_academic_year_id | UUID | References `academic_years(id)` |
| from_class_id | UUID | References `classes(id)` |
| to_academic_year_id | UUID | References `academic_years(id)` |
| to_class_id | UUID | References `classes(id)` |
| promotion_status | TEXT | `promoted`, `retained`, `transferred`, `completed` |
| reason | TEXT | Explanation for retention/transfer |
| decided_by | UUID | References `users(id)` |
| decided_at | TIMESTAMPTZ | |
| applied_to_enrollment | BOOL | Whether enrollment record was created |

### Business Rules

1. **Year close prerequisite**: An academic year can only be closed when all assessments are
   entered and all attendance is recorded (soft check — warning, not hard block).

2. **Promotion logic**:
   - Students with passing grades in all compulsory subjects → `promoted` to next grade year.
   - Students failing compulsory subjects → `retained` (repeat same grade year).
   - Students leaving the school → `transferred` (no new enrollment).
   - Students completing final level → `completed` (leaving certificate).

3. **Enrollment creation**: When a student is promoted, a new enrollment record is created
   for the target academic year and class. The old enrollment's status changes to `completed`.

4. **Idempotency**: Promotion can be run multiple times; already-promoted students are skipped.

5. **Transfer between schools**: Requires creating a new student record at the destination
   school (no cross-school student records due to multi-tenancy).

### API Surface

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/api/v1/academic-years/{id}/close` | POST | Close an academic year |
| `/api/v1/academic-years/{id}/promote` | POST | Apply promotion for all students |
| `/api/v1/student-promotions` | GET/POST | List or create promotion decisions |
| `/api/v1/student-promotions/{id}` | GET/PUT/DELETE | Single promotion decision |
| `/api/v1/students/{id}/promotion-history` | GET | View a student's promotion history |

## Alternatives Considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| Manual enrollment creation each year | Simplest | Error-prone; no audit trail; no promotion logic | Rejected — not operational |
| Automatic promotion based on grades only | Fully automated | No human override for edge cases (illness, special needs) | Rejected — needs manual review |
| Manual promotion decisions + auto enrollment (chosen) | Human oversight + efficient enrollment creation | Requires teacher/admin review time | Accepted — balanced approach |

## Consequences

### Positive

- Formal audit trail of promotion decisions.
- Bulk enrollment creation for new academic year.
- Retention and transfer handling.
- Multi-tenancy preserved — all promotion data scoped to `school_id`.

### Negative

- Promotion review workload for large schools (hundreds of students).
- Complexity in handling edge cases (mid-year transfers, repeating students).

### Neutral / Risks

- Promotion rules vary by country (Kenya CBC vs. Rwanda vs. Tanzania vs. Uganda) — may need
  country-specific promotion logic in the future.
- Failed promotions (retained students) need special handling for class assignment.

## Links

- Students: `docs/specs/041-students-management.md`
- Classes/streams: `docs/specs/043-classes-streams.md`
- Academic years/terms: `docs/specs/044-academic-years-terms.md`
- Assessments & grading: `docs/specs/046-assessments-grading.md`
- Multi-tenancy: `docs/adr/0002-multi-tenancy-model.md`
- Age is informational: `docs/adr/0010-local-assessments-only.md`