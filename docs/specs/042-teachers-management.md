# SPEC-042: Teachers Management

Endpoint: Role-scoped under `/api/v1/teachers`

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-042 |
| title | Teachers Management |
| status | approved |
| depends_on | specs/glossary.md, specs/034-owner-role.md, specs/035-admin-role.md, specs/036-teacher-role.md, ADR-0014 (teacher-qualification-subject-assignment), ADR-0017 (data-protection-child-privacy) |
| api_endpoint | `GET/POST/PATCH/DELETE /api/v1/teachers`, `GET /api/v1/teachers/:id` |
| owner | fullstack |

## Summary

Teacher management handles school staff records. Teachers are distinct from system users — a teacher record represents a staff member with an employee number, not necessarily a login account. Teachers are assigned to classes and subjects via `teacher_qualifications`. Teachers create assessments, enter results, and mark attendance for their assigned streams (ADR-0014).

## Entities

### `teachers`

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| school_id | UUID | NOT NULL | FK → schools.id |
| employee_number | TEXT | NOT NULL | Unique within school |
| full_name | TEXT | NOT NULL | |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |
| updated_at | TIMESTAMPTZ | NOT NULL | Default now() |

### `teacher_qualifications`

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| teacher_id | UUID | NOT NULL | FK → teachers.id |
| subject_id | UUID | NOT NULL | FK → school_subjects.id |
| education_level_id | UUID | NOT NULL | FK → education_levels.id |
| qualification | TEXT | NOT NULL | e.g. "B.Ed Mathematics" |
| registration_number | TEXT | NULL | Teacher council registration |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |
| updated_at | TIMESTAMPTZ | NOT NULL | Default now() |

## Endpoints

### List teachers: `GET /api/v1/teachers`

**Authorization:** `rbac.RequireViewer` — all authenticated users with an active school can list teachers.

**Scope:**
- `owner`, `admin`: all teachers in the school
- `teacher`: all teachers in the school (teacher role can see peer list)
- `viewer`: 403 — viewers cannot see teacher lists (per role spec)
- `guardian`: 403 — guardians cannot see teacher lists

### Get teacher detail: `GET /api/v1/teachers/:id`

**Authorization:** `rbac.RequireViewer` — owner, admin, teacher can view any teacher in the school. Viewer and guardian: 403.

### Create teacher: `POST /api/v1/teachers`

| Body field | Type | Required | Notes |
|------------|------|----------|-------|
| employee_number | string | Yes | Unique within school |
| full_name | string | Yes | |

**Authorization:** `rbac.RequireAdmin` — owners and admins only.

### Update teacher: `PATCH /api/v1/teachers/:id`

| Body field | Type | Required | Notes |
|------------|------|----------|-------|
| full_name | string | No | |
| employee_number | string | No | Must remain unique within school |

**Authorization:** `rbac.RequireAdmin`.

### Deactivate teacher: `DELETE /api/v1/teachers/:id`

**Authorization:** `rbac.RequireAdmin`.

**Business rule:** Soft delete. Cannot deactivate a teacher who has active assessments or attendance records in the current term without reassigning those records first.

## Authorization matrix by role

| Action | Owner | Admin | Teacher | Viewer | Guardian |
|--------|-------|-------|---------|--------|--------|
| List teachers | Yes | Yes | Yes | No | No |
| View teacher detail | Yes | Yes | Yes | No | No |
| Create teacher | Yes | Yes | No | No | No |
| Update teacher | Yes | Yes | No | No | No |
| Deactivate teacher | Yes | Yes | No | No | No |

## Business rules

1. **Employee number is unique within a school.** Two teachers in the same school cannot share an employee number.
2. **Teacher vs. system user.** A teacher record does not imply a system user account. Teachers who need to log in (to enter results, mark attendance) must also have a `user_schools` record with role `teacher`.
3. **Qualification scoping.** `teacher_qualifications` links a teacher to subjects and levels they are qualified to teach. This determines which classes and subjects a teacher can create assessments for.
4. **Soft delete.** Deactivating a teacher sets `deleted_at`. Historical records (assessments created, attendance recorded) are preserved with the teacher ID reference.

## Tests required

| Test type | What to verify |
|-----------|----------------|
| Unit | Owner/admin can create a teacher with a unique employee number |
| Unit | Duplicate employee number within a school returns 400 |
| Unit | Teacher can view the teachers list |
| Unit | Viewer cannot access teacher list (403) |
| Unit | Guardian cannot access teacher list (403) |
| Unit | Admin can deactivate a teacher |
| Integration | GET `/api/v1/teachers` returns all teachers for the active school |

## Acceptance criteria

Given a school admin creates a teacher:
- When the employee number is unique within the school, then the teacher record is created.
- When the employee number duplicates an existing teacher, then a 400 error is returned.

Given a teacher views the teachers list:
- When authenticated as a teacher in the school, then all teachers in the school are returned (teacher role can see peer list).

Given a viewer attempts to view the teachers list:
- When authenticated as a viewer, then a 403 error is returned.

## Open questions

- Can a teacher record be linked to a system user account for login purposes?
- Should teachers be able to view other teachers' qualifications?

## Links

- Glossary: `specs/glossary.md`
- RBAC: `docs/adr/0019-rbac-authorization.md`
- Role specs: `specs/034-owner-role.md` through `specs/038-guardian-role.md`
- Teacher qualifications: `docs/adr/0014-teacher-qualification-subject-assignment.md`
- Data protection: `docs/adr/0017-data-protection-child-privacy.md`
- Students management: `specs/041-students-management.md`
- Subjects: `specs/045-subjects-curriculum.md`
