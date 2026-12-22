# SPEC-044: Academic Years & Terms

Endpoint: Role-scoped under `/api/v1/academic-years`, `/api/v1/terms`

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-044 |
| title | Academic Years & Terms |
| status | draft |
| depends_on | specs/glossary.md, specs/034-owner-role.md, specs/035-admin-role.md, ADR-0007 (table-driven-education-configuration), ADR-0020 (education-configuration-migrations-seeding) |
| api_endpoint | `GET/POST/PATCH /api/v1/academic-years`, `GET /api/v1/academic-years/:id`, `GET/POST/PATCH /api/v1/terms`, `GET /api/v1/terms/:id` |
| owner | fullstack |

## Summary

Academic years and terms define the temporal structure of school operations. An **academic year** is a school-specific period (e.g. "2025", "2026") with start and end dates. **Terms** subdivide an academic year (e.g. "Term 1", "Term 2", "Term 3") with their own start and end dates. Assessments and attendance are recorded within a term context. Only one academic year is active at a time per school.

## Entities

### `academic_years`

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| school_id | UUID | NOT NULL | FK → schools.id |
| year_label | TEXT | NOT NULL | e.g. "2025", "2026" |
| start_date | DATE | NOT NULL | Academic year start |
| end_date | DATE | NOT NULL | Academic year end |
| is_active | BOOL | NOT NULL | Default false — only one active per school |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |
| updated_at | TIMESTAMPTZ | NOT NULL | Default now() |

### `academic_terms`

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| school_id | UUID | NOT NULL | FK → schools.id |
| academic_year_id | UUID | NOT NULL | FK → academic_years.id |
| term_name | TEXT | NOT NULL | e.g. "Term 1", "Term 2", "Term 3" |
| start_date | DATE | NOT NULL | Term start date (school-set) |
| end_date | DATE | NOT NULL | Term end date (school-set) |
| sort_order | INT | NOT NULL | Order within the year |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |

## Endpoints

### Academic years

- `GET /api/v1/academic-years` — list academic years for the active school (RequireViewer)
- `POST /api/v1/academic-years` — create an academic year (RequireAdmin)
- `PATCH /api/v1/academic-years/:id` — update an academic year, including setting `is_active` (RequireAdmin)
- `GET /api/v1/academic-years/active` — get the currently active academic year (RequireViewer)

### Terms

- `GET /api/v1/terms` — list terms for the active school/year (RequireViewer)
  - Query params: `academic_year_id`
- `POST /api/v1/terms` — create a term within an academic year (RequireAdmin)
- `PATCH /api/v1/terms/:id` — update a term (RequireAdmin)
- `GET /api/v1/terms/:id` — get term detail (RequireViewer)

## Authorization matrix by role

| Action | Owner | Admin | Teacher | Viewer | Guardian |
|--------|-------|-------|---------|--------|--------|
| List academic years | Yes | Yes | Yes | Yes | No |
| Create academic year | Yes | Yes | No | No | No |
| Set active academic year | Yes | Yes | No | No | No |
| List terms | Yes | Yes | Yes | Yes | No |
| Create term | Yes | Yes | No | No | No |

## Business rules

1. **One active academic year per school.** Setting `is_active = true` on one year automatically sets `is_active = false` on all other years for the same school.
2. **Terms belong to one academic year.** A term cannot exist without a parent academic year.
3. **Term dates within year bounds.** Term start/end dates must fall within the parent academic year's start/end dates.
4. **Unique sort order.** Within an academic year, term `sort_order` values are unique (e.g. Term 1 = 1, Term 2 = 2, Term 3 = 3).
5. **Active year drives assessments.** Teachers create assessments and record attendance within the context of the active academic year and its terms.
6. **No overlapping terms.** Terms within the same academic year cannot have overlapping date ranges.

## Tests required

| Test type | What to verify |
|-----------|----------------|
| Unit | Admin can create an academic year and set it as active |
| Unit | Setting one year active deactivates all other years for the same school |
| Unit | Term dates outside parent year bounds return 400 |
| Unit | Duplicate sort order within a year returns 400 |
| Unit | Teacher can list academic years and terms |
| Unit | Guardian cannot access academic years (403) |
| Integration | GET `/api/v1/academic-years/active` returns the single active year |

## Acceptance criteria

Given a school admin creates academic years:
- When year "2025" is set active, then year "2024" (if previously active) is automatically set inactive.
- When only one year can be active at a time, then activating a second year deactivates the first.

Given a school admin creates terms:
- When a term's start date is before the academic year's start date, then a 400 error is returned.
- When two terms in the same year have the same sort_order, then a 400 error is returned.

## Open questions

- Is there a formal "close academic year" process that locks historical data?
- Can terms be renamed mid-year?

## Links

- Glossary: `specs/glossary.md`
- RBAC: `docs/adr/0019-rbac-authorization.md`
- Role specs: `specs/034-owner-role.md` through `specs/038-guardian-role.md`
- Education configuration: `docs/adr/0007-table-driven-education-configuration.md`
- Migrations & seeding: `docs/adr/0020-education-configuration-migrations-seeding.md`
- Students management: `specs/041-students-management.md`
- Classes & streams: `specs/043-classes-streams.md`
