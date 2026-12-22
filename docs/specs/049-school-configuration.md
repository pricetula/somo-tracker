# SPEC-049: School Configuration & Seeding

Endpoint: Role-scoped under `/api/v1/schools`, `/api/v1/schools/subjects`, `/api/v1/schools/grading-bands`

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-049 |
| title | School Configuration & Seeding |
| status | draft |
| depends_on | specs/glossary.md, specs/034-owner-role.md, specs/035-admin-role.md, specs/044-academic-years-terms.md, specs/045-subjects-curriculum.md, ADR-0007 (table-driven-education-configuration), ADR-0008 (per-school-configuration-overrides), ADR-0020 (education-configuration-migrations-seeding), ADR-0030 (async-per-school-seeding) |
| api_endpoint | `GET/PATCH /api/v1/schools/:id`, `GET/POST/PATCH /api/v1/schools/subjects`, `GET/POST/PATCH /api/v1/schools/grading-bands` |
| owner | fullstack |

## Summary

School configuration manages per-school settings and reference data. When a school is created during onboarding, it selects an `education_system_id`, and the system seeds school-level configuration (grade years, subjects, streams, classes, academic years, terms, grading scales/bands) based on that education system's defaults. School admins can override these settings for their school only. Seeding is asynchronous per ADR-0030 to avoid blocking the onboarding response.

## Entities

### `schools` (configuration columns)

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| organization_id | UUID | NOT NULL | FK → organizations.id |
| name | TEXT | NOT NULL | School display name |
| country_id | UUID | NULL | FK → countries.id |
| education_system_id | UUID | NULL | FK → education_systems.id (selected at creation) |
| school_type | TEXT | NULL | e.g. "public", "private", "boarding", "day" |
| language_of_instruction | TEXT | NOT NULL | Default "English" |
| registration_number | TEXT | NULL | Local registration identifier |
| status | TEXT | NOT NULL | `active`, `suspended`, `revoked` |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |
| updated_at | TIMESTAMPTZ | NOT NULL | Default now() |
| deleted_at | TIMESTAMPTZ | NULL | Soft delete |

### `school_grading_scales`

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| school_id | UUID | NOT NULL | FK → schools.id |
| education_system_id | UUID | NOT NULL | FK → education_systems.id |
| name | TEXT | NOT NULL | e.g. "School Default Grading Scale" |
| is_default | BOOL | NOT NULL | Default false |
| is_active | BOOL | NOT NULL | Default true |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |
| updated_at | TIMESTAMPTZ | NOT NULL | Default now() |

### `school_grading_bands`

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| school_grading_scale_id | UUID | NOT NULL | FK → school_grading_scales.id |
| grade | TEXT | NOT NULL | e.g. "A", "B+", "EE1", "ME1" |
| scale_type | TEXT | NOT NULL | `percentage` or `rubric`. Default `percentage`. |
| rubric_level | TEXT | NULL | When `scale_type='rubric'` |
| min_score | DECIMAL | NOT NULL | Inclusive lower bound |
| max_score | DECIMAL | NOT NULL | Inclusive upper bound |
| sort_order | INT | NOT NULL | Ordering within the scale |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |
| updated_at | TIMESTAMPTZ | NOT NULL | Default now() |

## Endpoints

### School CRUD

- `GET /api/v1/schools/active` — get the active school from session (RequireViewer)
- `PATCH /api/v1/schools/:id` — update school settings (RequireAdmin)
  - Updatable: `name`, `school_type`, `language_of_instruction`, `registration_number`
  - Not updatable: `education_system_id` (requires data migration), `organization_id`

### School subjects

- `GET /api/v1/schools/subjects` — list school subjects (RequireViewer)
- `POST /api/v1/schools/subjects` — add/activate a subject (RequireAdmin)
- `PATCH /api/v1/schools/subjects/:id` — update compulsory/active flags (RequireAdmin)

### School grading bands

- `GET /api/v1/schools/grading-bands` — list grading bands for the active scale (RequireViewer)
- `POST /api/v1/schools/grading-bands` — create a grading band (RequireAdmin)
- `PATCH /api/v1/schools/grading-bands/:id` — update a grading band (RequireAdmin)

## Authorization matrix by role

| Action | Owner | Admin | Teacher | Viewer | Guardian |
|--------|-------|-------|---------|--------|--------|
| View school settings | Yes | Yes | Yes | Yes | No |
| Update school settings | Yes | Yes | No | No | No |
| List school subjects | Yes | Yes | Yes | Yes | No |
| Update school subjects | Yes | Yes | No | No | No |
| List grading bands | Yes | Yes | Yes | Yes | No |
| Update grading bands | Yes | Yes | No | No | No |

## Business rules

1. **One education system per school.** `education_system_id` is set at creation and cannot be changed via the API (changing it requires a data migration).
2. **School-scoped overrides.** Grading scales, subjects, term dates, and language of instruction are configurable per school and do not affect other schools using the same education system.
3. **Seeding on creation.** When a school is created with an `education_system_id`, the system seeds `grade_years`, `school_subjects`, `streams`, `classes`, `academic_years`, `academic_terms`, and `school_grading_scales`/`bands` from system defaults.
4. **Async seeding.** Per ADR-0030, seeding runs asynchronously via `school_seeding_outbox` to avoid blocking the onboarding response. The school is usable immediately; configuration completes in the background.
5. **Normalized rows only.** All configuration data is stored as normalized relational rows. JSONB is prohibited for configuration data (ADR-0007).
6. **Idempotent seeding.** Seeding is safe to re-run; duplicate rows are not created.

## Tests required

| Test type | What to verify |
|-----------|----------------|
| Unit | Admin can update school settings (name, type, language) |
| Unit | Admin cannot change `education_system_id` via API (400) |
| Unit | Admin can create a grading band |
| Unit | Teacher can view school settings |
| Unit | Viewer can view school settings |
| Unit | Guardian cannot access school settings (403) |
| Integration | School creation seeds default configuration |

## Acceptance criteria

Given a school admin updates school settings:
- When the school name is changed, then the change persists for that school only.
- When `education_system_id` is attempted to be changed, then a 400 error is returned.

Given a school is created with an education system:
- When seeding completes, then `school_subjects`, `grade_years`, `streams`, `classes`, `academic_years`, and `academic_terms` contain default rows.

Given an admin creates a grading band:
- When `min_score` > `max_score`, then a 400 error is returned.

## Open questions

- Can a school switch education systems after creation (data migration path)?
- Is there a UI for reviewing seeding status (pending/complete/failed)?

## Links

- Glossary: `specs/glossary.md`
- RBAC: `docs/adr/0019-rbac-authorization.md`
- Role specs: `specs/034-owner-role.md` through `specs/038-guardian-role.md`
- Education configuration: `docs/adr/0007-table-driven-education-configuration.md`
- Per-school config overrides: `docs/adr/0008-per-school-configuration-overrides.md`
- Migrations & seeding: `docs/adr/0020-education-configuration-migrations-seeding.md`
- Async seeding: `docs/adr/0030-async-per-school-seeding.md`
- Subjects: `specs/045-subjects-curriculum.md`
- Academic years & terms: `specs/044-academic-years-terms.md`
