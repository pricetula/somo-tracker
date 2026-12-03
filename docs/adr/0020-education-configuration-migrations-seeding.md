# ADR-0020: Education Configuration Migrations & Seeding

## Metadata

| Field | Value |
|-------|-------|
| id | ADR-0020 |
| title | Education Configuration Migrations & Seeding |
| status | accepted |
| date | 2026-11-25 |
| author | backend |
| deciders | backend, product |
| relates_to | SPEC-006, ADR-0007, ADR-0008, ADR-0009, ADR-0012, ADR-0013, ADR-0014, SPEC-019 |

## Status

accepted

## Context

SPEC-006 defines education configuration tables (`countries`, `education_systems`, `education_levels`, `grading_scales`, `grading_bands`, `subjects`, `topics`, `sub_topics`, plus school-scoped tables). Migration files `00000000000006` through `00000000000011` create these tables.

The core `schools` table (migration `00000000000005_school_education_system.sql`) already has `country_id`, `education_system_id`, `school_type`, `language_of_instruction`, `registration_number` columns.

Per ADR-0007, seed data must be idempotent and run safely on every server start. Global seed data (countries, education systems, levels, grading scales/bands, subjects, topics, sub_topics) is not owned by any school and runs automatically on app startup.

## Decision

Adopt a **migration + automatic startup seeding** strategy:

### 1. Migrations (already applied)

- `00000000000005_school_education_system.sql` — adds `country_id`, `education_system_id`, etc. to `schools`
- `00000000000006_countries_systems_levels.sql` — `countries`, `education_systems`, `education_levels`
- `00000000000007_system_levels_grading.sql` — `grading_scales`, `grading_bands`
- `00000000000008_subjects_terms.sql` — `subjects`, `topics`, `sub_topics`
- `00000000000009_school_config.sql` — `school_subjects`, `academic_years`, `academic_terms`, `grade_years`, `streams`, `classes`
- `00000000000010_domain.sql` — `teachers`, `students`, `enrollments`, `assessment_types`, `assessments`, `assessment_results`, `guardians`, `student_guardians`, `attendance_records`, `teacher_qualifications`, `consent_records`

Unique constraints and deterministic keys support idempotent seeding. Nullable scope requires special
attention: PostgreSQL treats NULL values as distinct in ordinary unique constraints, so global
grading scales use a partial unique index or `UNIQUE NULLS NOT DISTINCT` rather than relying on a
nullable-column conflict target.

### 2. Seeding strategy

**Global seed data** runs automatically on every app startup in `app.New()` after migrations, via
`seed.Run()` (`backend/internal/platform/seed`). Every insert is conflict-safe, global rows use a
null-safe uniqueness rule, and repeated or concurrent startup does not duplicate reference data.

**Manual seeding:** `make db-seed` or `cd backend && go run ./cmd/seed` (requires `DATABASE_URL`).

**Per-school seed data** (school-level grading scales and bands, subjects, academic years/terms,
grade years, streams, and classes) is created through `SeedSchoolConfig`. The complete operation is
transactional and idempotent: every row has a deterministic conflict target, and running the
operation again produces the same row counts.

### 3. Seed data (current)

Seed files live in `backend/seed/global/`, generated from CBC curriculum JSONs in `backend/seed/cbc/`.

| File | Rows | Source |
|------|------|--------|
| `countries.json` | 1 | Kenya (KE) |
| `education_systems.json` | 1 | CBC for Kenya |
| `education_levels.json` | 5 | Early Years, Lower Primary, Upper Primary, Junior Secondary, Senior Secondary |
| `grading_scales.json` | 1 | CBC Default Grading Scale (percentage) |
| `grading_bands.json` | 5 | A–E percentage bands |
| `subjects.json` | 143 | CBC subjects across all levels |
| `topics.json` | 320 | CBC strands |
| `sub_topics.json` | 371 | CBC sub-strands |

## Alternatives Considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| Seed via migration `Up` scripts | Runs once at migration time | Data changes require new migrations | Rejected — seed data evolves independently |
| Seed via separate CLI script only | Separate concern | Easy to forget; not tied to server start | Rejected — ADR-0007 requires seeding on start |
| Seed on server start (chosen) | Idempotent, always up-to-date | Slightly longer startup | Accepted |

## Consequences

### Positive

- Seed data is idempotent and runs on every server start — safe for deploys and local development.
- Adding a new country or changing seed data is a JSON file change, not a code deploy.
- `ON CONFLICT` upserts mean re-seeding updates existing rows rather than duplicating.

### Negative

- Server startup includes seeding overhead (acceptable for current scale).
- Seed data accuracy depends on CBC curriculum; must be reviewed before launch.

### Neutral / Risks

- If seeding fails mid-startup, the app fails fast rather than starting with incomplete configuration.
- Per-school seeding must be fully idempotent and concurrency-safe; a partial conflict-safe upsert is
  not sufficient.

## Implementation Notes

1. **Seed function**: `seed.Run(ctx, db, log)` in `backend/internal/platform/seed/seed.go`, called from `app.New()` after migrations.
2. **CLI command**: `backend/cmd/seed/main.go` — standalone seeder reading `DATABASE_URL`.
3. **Seed data directory**: `backend/seed/global/` — JSON files, one per table. The production
   artifact embeds the required migration and seed assets; startup does not depend on the process
   working directory.
4. **UUIDv7**: All tables use `uuidv7()` default, consistent with existing schema.
5. **Concurrency**: Startup/reference-data writes use a transaction and a concurrency-safe claim or
   advisory lock so multiple API replicas cannot duplicate rows.

## Links

- Spec: `docs/specs/006-education-system-configuration.md`
- Backend production contract: `docs/specs/019-backend-production-contract.md`
- Parent ADR: `docs/adr/0007-table-driven-education-configuration.md`
- Per-school overrides: `docs/adr/0008-per-school-configuration-overrides.md`
- Seed package: `backend/internal/platform/seed/seed.go`
- Seed CLI: `backend/cmd/seed/main.go`
