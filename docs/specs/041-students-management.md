# SPEC-041: Students Management

Endpoint: Role-scoped under `/api/v1/students`

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-041 |
| title | Students Management |
| status | approved |
| depends_on | specs/glossary.md, specs/034-owner-role.md, specs/035-admin-role.md, specs/036-teacher-role.md, specs/037-viewer-role.md, specs/038-guardian-role.md, ADR-0011 (education-scope-constraints), ADR-0017 (data-protection-child-privacy) |
| api_endpoint | `GET/POST/PATCH/DELETE /api/v1/students`, `GET /api/v1/students/:id`, `POST /api/v1/students/enroll` (bulk), `POST /api/v1/students/bulk-delete` (bulk) |
| owner | fullstack |

## Summary

Student management is the core learner record domain. Students are enrolled at a school, assigned an admission number, and linked to classes via enrollments for each academic year. Student data is child-protected: date of birth is informational only and never used for grade placement. Access is role-scoped — owners and admins manage all students; teachers see only students in their assigned classes; viewers and guardians see only their own (guardians: linked children; viewers: none unless also a guardian).

## Entities

### `students`

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| school_id | UUID | NOT NULL | FK → schools.id |
| admission_number | TEXT | NOT NULL | Unique within school |
| full_name | TEXT | NOT NULL | |
| date_of_birth | DATE | NULL | Informational only; never used for placement |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |
| updated_at | TIMESTAMPTZ | NOT NULL | Default now() |
| deleted_at | TIMESTAMPTZ | NULL | Soft delete |

### `enrollments`

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| school_id | UUID | NOT NULL | FK → schools.id |
| student_id | UUID | NOT NULL | FK → students.id |
| class_id | UUID | NOT NULL | FK → classes.id |
| academic_year_id | UUID | NOT NULL | FK → academic_years.id |
| status | TEXT | NOT NULL | `active`, `withdrawn`, `transferred`, `completed` |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |
| updated_at | TIMESTAMPTZ | NOT NULL | Default now() |

## Endpoints

### List students: `GET /api/v1/students`

| Query param | Type | Notes |
|-------------|------|-------|
| cursor | string | Pagination cursor |
| limit | integer | Page size (default 20, max 100) |
| search | string | Filter by admission number or full name |
| class_id | UUID | Filter by class |
| status | string | Filter by enrollment status |
| academic_year_id | UUID | Filter by academic year |

**Authorization:** `rbac.RequireViewer` — all authenticated users with an active school can list students, but results are filtered by role scope.

**Response:** paginated list of students with enrollment info for the active academic year.

### Get student detail: `GET /api/v1/students/:id`

**Authorization:**
- `owner`, `admin`: any student in the school
- `teacher`: only students in classes they teach (per teacher_qualification subject/class assignment)
- `viewer`: 403 — viewers cannot see student details unless also a guardian (see guardian rules)
- `guardian`: only their linked children (via student_guardians)

### Create student: `POST /api/v1/students`

| Body field | Type | Required | Notes |
|------------|------|----------|-------|
| admission_number | string | Yes | Unique within school |
| full_name | string | Yes | |
| date_of_birth | date | No | Informational only |

**Authorization:** `rbac.RequireAdmin` — owners and admins can create students. Teachers cannot create students.

### Update student: `PATCH /api/v1/students/:id`

| Body field | Type | Required | Notes |
|------------|------|----------|-------|
| full_name | string | No | |
| date_of_birth | date | No | Informational only |

**Authorization:** `rbac.RequireAdmin` — owners and admins can update any student. Email/admission_number changes require account recovery flow (ADR-0026).

### Enroll student: `POST /api/v1/students/:id/enroll`

| Body field | Type | Required | Notes |
|------------|------|----------|-------|
| class_id | UUID | Yes | Must belong to same school |
| academic_year_id | UUID | Yes | Must belong to same school |

**Authorization:** `rbac.RequireAdmin`.

**Business rule:** A student can have only one active enrollment per academic year (`UNIQUE (student_id, academic_year_id)`).

### Withdraw/transfer student: `POST /api/v1/students/:id/withdraw`

| Body field | Type | Required | Notes |
|------------|------|----------|-------|
| status | string | Yes | `withdrawn` or `transferred` |
| effective_date | date | No | Defaults to today |

**Authorization:** `rbac.RequireAdmin`.

**Business rule:** Sets enrollment status to `withdrawn`/`transferred`; does not delete the student record. Historical assessment results and attendance records are preserved.

### Deactivate student: `DELETE /api/v1/students/:id` (soft delete)

**Authorization:** `rbac.RequireAdmin` (owner or admin).

**Business rule:** Sets `deleted_at` on the student record. All enrollments are marked `withdrawn`. Cannot deactivate a student with active enrollments in the current academic year without first withdrawing them.

## Authorization matrix by role

| Action | Owner | Admin | Teacher | Viewer | Guardian |
|--------|-------|-------|---------|--------|--------|
| List all students | Yes | Yes | Only own class students | No | Only linked children |
| View student detail | Yes | Yes | Only own class students | No | Only linked children |
| Create student | Yes | Yes | No | No | No |
| Update student | Yes | Yes | No | No | No |
| Enroll student | Yes | Yes | No | No | No |
| Withdraw student | Yes | Yes | No | No | No |
| Deactivate student | Yes | Yes | No | No | No |

## Business rules

1. **One active enrollment per student per academic year.** A student cannot be enrolled in two classes for the same year.
2. **Admission number is unique within a school.** Two students in the same school cannot share an admission number.
3. **Date of birth is informational only.** Never used for grade placement, stream assignment, or progression decisions (ADR-0011).
4. **Child privacy.** Student data is protected under ADR-0017. Guardians see only their linked children. Assessment results and attendance are not exposed to viewers or guardians in MVP (deferred to report cards).
5. **Soft delete.** Deactivating a student sets `deleted_at` and marks enrollments as withdrawn. No data is hard-deleted.
6. **No self-service.** Students cannot create, update, or delete their own records — all changes go through admin/owner.

## Tests required

| Test type | What to verify |
|-----------|----------------|
| Unit | Owner/admin can create a student with a unique admission number |
| Unit | Duplicate admission number within a school returns 400 |
| Unit | Teacher can list only students in their assigned classes |
| Unit | Viewer cannot access student detail (403) |
| Unit | Guardian can see only their linked children |
| Unit | Student cannot be enrolled in two classes for the same academic year |
| Unit | Bulk enroll returns per-student success/failure (partial failure) |
| Unit | Bulk delete returns per-student success/failure (partial failure) |
| Integration | GET `/api/v1/students` returns paginated results for the active school |
| Integration | POST `/api/v1/students/enroll` creates enrollment records for multiple students |
| Integration | POST `/api/v1/students/bulk-delete` soft-deletes multiple students |

## Acceptance criteria

Given a school admin creates a student:
- When the admission number is unique within the school, then the student is created and returned with a generated UUID.
- When the admission number duplicates an existing school, then a 400 error is returned.

Given a school admin bulk-enrolls students:
- When student IDs, class ID, and academic year ID are provided, then each student without an existing active enrollment for that year is enrolled and returned in `enrolled_ids`.
- When a student already has an active enrollment for that year, then that student appears in `failed` with code `ACTIVE_ENROLLMENT_EXISTS` and other students are still enrolled.

Given a school admin bulk-deletes students:
- When student IDs are provided, then each existing student is soft-deleted and returned in `deleted_ids`.
- When a student ID doesn't exist, then that ID appears in `failed` with code `NOT_FOUND` and other students are still deleted.

Given a teacher views the students list:
- When the teacher is assigned to Class "Grade 4A", then only students enrolled in "Grade 4A" for the active academic year are returned.

Given a guardian logs in:
- When the guardian has linked children via `student_guardians`, then GET `/api/v1/students/:id` returns only those children; all other students return 403.

## Open questions

- Can a student be re-enrolled after withdrawal (same academic year, different class)?
- Should admission numbers auto-generate or be manually entered?
- Do guardians see assessment results and attendance for their children in MVP, or is that deferred to report cards?

## Notes

- RBAC scoping beyond `RequireAdmin`/`RequireViewer` is deferred under ADR-0019 (MVP limitation). Teacher/viewer/guardian row-level scoping is documented in the authorization matrix but not yet enforced.
- The per-student `enroll` and `withdraw` endpoints from the original spec were replaced with bulk variants (`POST /api/v1/students/enroll`, `POST /api/v1/students/bulk-delete`) to match frontend UX patterns for selecting multiple students in the DataTable.

## Links

- Glossary: `specs/glossary.md`
- RBAC: `docs/adr/0019-rbac-authorization.md`
- Role specs: `specs/034-owner-role.md` through `specs/038-guardian-role.md`
- Education scope: `docs/adr/0011-education-scope-constraints.md`
- Data protection: `docs/adr/0017-data-protection-child-privacy.md`
- Classes & streams: `specs/043-classes-streams.md`
- Academic years: `specs/044-academic-years-terms.md`
