# SPEC-045: Subjects & Curriculum

Endpoint: Role-scoped under `/api/v1/subjects`, `/api/v1/school-subjects`

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-045 |
| title | Subjects & Curriculum |
| status | draft |
| depends_on | specs/glossary.md, specs/034-owner-role.md, specs/035-admin-role.md, specs/036-teacher-role.md, ADR-0007 (table-driven-education-configuration), ADR-0011 (education-scope-constraints) |
| api_endpoint | `GET/POST/PATCH /api/v1/school-subjects`, `GET /api/v1/school-subjects/:id`, `GET /api/v1/subjects` (system catalog) |
| owner | fullstack |

## Summary

Subjects define what is taught at each education level. System-level `subjects` are seeded per education system and level (e.g. CBC Mathematics for Lower Primary). `school_subjects` are the per-school instantiation — a school admin activates/deactivates subjects and sets compulsory/optional flags per level. Teachers are linked to subjects via `teacher_qualifications`. Assessments are created per class, subject, and term.

## Entities

### `subjects` (system-level catalog)

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| education_system_id | UUID | NOT NULL | FK → education_systems.id |
| education_level_id | UUID | NOT NULL | FK → education_levels.id |
| code | TEXT | NOT NULL | e.g. "MATH_G1", "ENG_G4" |
| name | TEXT | NOT NULL | e.g. "Mathematical Activities", "English" |
| is_compulsory_default | BOOL | NOT NULL | Default true |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |

### `school_subjects` (per-school instantiation)

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| school_id | UUID | NOT NULL | FK → schools.id |
| education_level_id | UUID | NOT NULL | FK → education_levels.id |
| code | TEXT | NOT NULL | e.g. "MATH_G1" |
| name | TEXT | NOT NULL | e.g. "Mathematical Activities" |
| is_compulsory | BOOL | NOT NULL | Default true (per-school override) |
| is_active | BOOL | NOT NULL | Default true |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |

## Endpoints

### System subjects (catalog)

- `GET /api/v1/subjects` — list system-level subjects (RequireViewer)
  - Query params: `education_system_id`, `education_level_id`, `is_compulsory_default`

### School subjects

- `GET /api/v1/school-subjects` — list subjects active at the school (RequireViewer)
  - Query params: `education_level_id`, `is_compulsory`, `is_active`
- `POST /api/v1/school-subjects` — activate/add a subject at the school (RequireAdmin)
- `PATCH /api/v1/school-subjects/:id` — update compulsory/active flags (RequireAdmin)
- `GET /api/v1/school-subjects/:id` — get subject detail (RequireViewer)

## Authorization matrix by role

| Action | Owner | Admin | Teacher | Viewer | Guardian |
|--------|-------|-------|---------|--------|--------|
| List system subjects | Yes | Yes | Yes | Yes | No |
| List school subjects | Yes | Yes | Yes | Yes | No |
| Create school subject | Yes | Yes | No | No | No |
| Update school subject | Yes | Yes | No | No | No |

## Business rules

1. **Seeded from system defaults.** When a school is created with an `education_system_id`, `school_subjects` rows are seeded from the system `subjects` table for all levels in that system.
2. **Per-school compulsory flag.** `is_compulsory` on `school_subjects` overrides the system `is_compulsory_default` for that school only.
3. **Active flag.** `is_active = false` hides the subject from new assessments but preserves historical assessment records.
4. **Unique per school + level + code.** `(school_id, education_level_id, code)` is unique.
5. **Teacher qualification linkage.** Teachers can only create assessments for subjects they are qualified to teach (per `teacher_qualifications`).

## Tests required

| Test type | What to verify |
|-----------|----------------|
| Unit | Admin can activate a school subject |
| Unit | Admin can set a subject as compulsory/optional |
| Unit | Teacher can list school subjects |
| Unit | Viewer can list school subjects |
| Unit | Guardian cannot access school subjects (403) |
| Integration | GET `/api/v1/school-subjects` returns subjects for the active school |

## Acceptance criteria

Given a school is created with the Kenyan CBC system:
- When the school is saved, then `school_subjects` contains CBC subjects for all levels in the system (seeded from system defaults).
- When a school admin sets Mathematics `is_compulsory = false`, then the change applies only to that school.

Given a teacher creates an assessment:
- When the teacher is qualified for Mathematics at Grade 4, then they can create an assessment for a Grade 4 class with Mathematics subject.

## Open questions

- Should subjects be editable per school (name, code) or only flags (compulsory, active)?
- Can a school add a subject not in the system catalog?

## Links

- Glossary: `specs/glossary.md`
- RBAC: `docs/adr/0019-rbac-authorization.md`
- Role specs: `specs/034-owner-role.md` through `specs/038-guardian-role.md`
- Education configuration: `docs/adr/0007-table-driven-education-configuration.md`
- Education scope: `docs/adr/0011-education-scope-constraints.md`
- Teachers management: `specs/042-teachers-management.md`
- Assessments & grading: `specs/046-assessments-grading.md`
