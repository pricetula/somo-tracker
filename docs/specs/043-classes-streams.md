# SPEC-043: Classes & Streams

Endpoint: Role-scoped under `/api/v1/classes`, `/api/v1/streams`, `/api/v1/grade-years`

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-043 |
| title | Classes & Streams |
| status | draft |
| depends_on | specs/glossary.md, specs/034-owner-role.md, specs/035-admin-role.md, specs/044-academic-years-terms.md, specs/045-subjects-curriculum.md, ADR-0007 (table-driven-education-configuration), ADR-0011 (education-scope-constraints) |
| api_endpoint | `GET/POST/PATCH /api/v1/classes`, `GET /api/v1/classes/:id`, `GET/POST/PATCH /api/v1/streams`, `GET /api/v1/streams/:id`, `GET/POST/PATCH /api/v1/grade-years`, `GET /api/v1/grade-years/:id` |
| owner | fullstack |

## Summary

Classes, streams, and grade years form the academic grouping structure of a school. A **grade year** represents a concrete grade level (e.g. "Grade 4", "PP2", "Form 1") within an education level. A **stream** is a section designation within a grade year (e.g. "East", "Blue", "A"). A **class** combines a grade year and a stream into a concrete teaching group (e.g. "Grade 4A", "Form 2B"). Students enroll into classes; teachers are assigned to classes; assessments and attendance are recorded per class.

## Entities

### `grade_years`

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| school_id | UUID | NOT NULL | FK → schools.id |
| education_level_id | UUID | NOT NULL | FK → education_levels.id |
| grade_name | TEXT | NOT NULL | Local name: "Grade 4", "PP2", "Standard 4", "S1" |
| grade_number | INT | NOT NULL | Numeric sequence within the level |
| is_active | BOOL | NOT NULL | Default true |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |
| updated_at | TIMESTAMPTZ | NOT NULL | Default now() |

### `streams`

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| school_id | UUID | NOT NULL | FK → schools.id |
| name | TEXT | NOT NULL | e.g. "East", "Blue", "A", "Yellow" |
| sort_order | INT | NOT NULL | Default 0 |
| is_active | BOOL | NOT NULL | Default true |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |
| updated_at | TIMESTAMPTZ | NOT NULL | Default now() |

### `classes`

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| school_id | UUID | NOT NULL | FK → schools.id |
| grade_year_id | UUID | NOT NULL | FK → grade_years.id |
| stream_id | UUID | NOT NULL | FK → streams.id |
| class_name | TEXT | NOT NULL | e.g. "Grade 4A", "Class 4Yellow" |
| is_active | BOOL | NOT NULL | Default true |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |
| updated_at | TIMESTAMPTZ | NOT NULL | Default now() |

## Endpoints

### Grade years

- `GET /api/v1/grade-years` — list grade years for the active school (RequireViewer)
- `POST /api/v1/grade-years` — create a grade year (RequireAdmin)
- `PATCH /api/v1/grade-years/:id` — update a grade year (RequireAdmin)

### Streams

- `GET /api/v1/streams` — list streams for the active school (RequireViewer)
- `POST /api/v1/streams` — create a stream (RequireAdmin)
- `PATCH /api/v1/streams/:id` — update a stream (RequireAdmin)

### Classes

- `GET /api/v1/classes` — list classes for the active school (RequireViewer)
  - Query params: `grade_year_id`, `stream_id`, `is_active`
- `POST /api/v1/classes` — create a class combining a grade year and stream (RequireAdmin)
- `PATCH /api/v1/classes/:id` — update a class (RequireAdmin)
- `GET /api/v1/classes/:id` — get class detail with enrolled student count (RequireViewer)

## Authorization matrix by role

| Action | Owner | Admin | Teacher | Viewer | Guardian |
|--------|-------|-------|---------|--------|--------|
| List grade years | Yes | Yes | Yes | Yes | No |
| Create grade year | Yes | Yes | No | No | No |
| List streams | Yes | Yes | Yes | Yes | No |
| Create stream | Yes | Yes | No | No | No |
| List classes | Yes | Yes | Yes | Yes | No |
| Create class | Yes | Yes | No | No | No |
| View class detail | Yes | Yes | Yes | Yes | No |

## Business rules

1. **Unique class per grade year + stream.** A `classes` row is unique on `(grade_year_id, stream_id)` — the same grade year and stream cannot create two classes.
2. **Composite foreign keys.** `classes.grade_year_id` and `classes.stream_id` both reference rows scoped to the same `school_id`, preventing cross-school class composition.
3. **Seeded on school creation.** When a school is created with an `education_system_id`, grade years are seeded from `education_levels.year_count` and default streams are created (e.g. "A", "B" or "East", "West").
4. **Class naming.** `class_name` is typically auto-generated as `{grade_name}{stream_name}` (e.g. "Grade 4" + "A" = "Grade 4A") but may be overridden by the school admin.
5. **Active/inactive.** Inactive grade years, streams, or classes cannot have new enrollments but retain historical data.

## Tests required

| Test type | What to verify |
|-----------|----------------|
| Unit | Admin can create a grade year, stream, and class |
| Unit | Duplicate `(grade_year_id, stream_id)` class returns 400 |
| Unit | Teacher can list classes and grade years |
| Unit | Viewer can list classes and grade years |
| Unit | Guardian cannot access classes (403) |
| Integration | GET `/api/v1/classes` returns classes with student counts for the active school |

## Acceptance criteria

Given a school admin creates classes:
- When a grade year "Grade 4" and stream "A" exist, then creating a class with those references produces `class_name` "Grade 4A".
- When a class already exists for the same grade year and stream, then a 400 error is returned.

Given a teacher views the classes list:
- When authenticated as a teacher, then all active classes for the school are returned (teacher can see all classes for assignment purposes).

Given a guardian attempts to view classes:
- When authenticated as a guardian, then a 403 error is returned.

## Open questions

- Can a class have multiple streams merged (e.g. combined class for small schools)?
- Should class capacity limits be enforced?

## Links

- Glossary: `specs/glossary.md`
- RBAC: `docs/adr/0019-rbac-authorization.md`
- Role specs: `specs/034-owner-role.md` through `specs/038-guardian-role.md`
- Education configuration: `docs/adr/0007-table-driven-education-configuration.md`
- Education scope: `docs/adr/0011-education-scope-constraints.md`
- Students management: `specs/041-students-management.md`
- Academic years & terms: `specs/044-academic-years-terms.md`
