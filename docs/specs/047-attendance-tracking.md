# SPEC-047: Attendance Tracking

Endpoint: Role-scoped under `/api/v1/attendance`

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-047 |
| title | Attendance Tracking |
| status | draft |
| depends_on | specs/glossary.md, specs/034-owner-role.md, specs/035-admin-role.md, specs/036-teacher-role.md, specs/041-students-management.md, specs/042-teachers-management.md, specs/043-classes-streams.md, specs/044-academic-years-terms.md, ADR-0012 (attendance-tracking), ADR-0017 (data-protection-child-privacy) |
| api_endpoint | `GET/POST/PATCH /api/v1/attendance`, `GET /api/v1/attendance/:date`, `GET /api/v1/attendance/student/:id` |
| owner | fullstack |

## Summary

Attendance records daily per-student attendance status. One row exists per student per school day. Teachers record attendance for their assigned classes. Status values are `present`, `absent`, `late`, or `excused`. Attendance data is child-protected under ADR-0017 — guardians can view attendance for their linked children only (deferred), viewers cannot see attendance.

## Entities

### `attendance_records`

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| school_id | UUID | NOT NULL | FK → schools.id |
| student_id | UUID | NOT NULL | FK → students.id |
| class_id | UUID | NOT NULL | FK → classes.id |
| academic_year_id | UUID | NOT NULL | FK → academic_years.id |
| attendance_date | DATE | NOT NULL | Date of attendance |
| status | TEXT | NOT NULL | `present`, `absent`, `late`, `excused` |
| recorded_by_teacher_id | UUID | NOT NULL | FK → teachers.id |
| recorded_at | TIMESTAMPTZ | NOT NULL | Default now() |
| updated_at | TIMESTAMPTZ | NOT NULL | Default now() |

## Endpoints

### List attendance: `GET /api/v1/attendance`

Query params: `class_id`, `student_id`, `attendance_date`, `start_date`, `end_date`, `academic_year_id`, `cursor`, `limit`

**Authorization:**
- `owner`, `admin`: all attendance records in the school
- `teacher`: only records for classes they teach
- `viewer`: 403
- `guardian`: 403 (deferred — guardians view attendance for linked children in a future release)

### Record attendance: `POST /api/v1/attendance`

| Body field | Type | Required | Notes |
|------------|------|----------|-------|
| student_id | UUID | Yes | Must be enrolled in the class |
| class_id | UUID | Yes | Must belong to same school |
| attendance_date | date | Yes | Defaults to today |
| status | string | Yes | `present`, `absent`, `late`, `excused` |

**Authorization:** `rbac.RequireTeacher` — the recording teacher must be assigned to the class.

**Business rule:** `UNIQUE (student_id, attendance_date)` — one record per student per day. Re-recording updates the existing record.

### Get attendance by date: `GET /api/v1/attendance/:date`

Returns all attendance records for a given date, optionally filtered by class.

**Authorization:** Same scoping as list.

### Get student attendance history: `GET /api/v1/attendance/student/:id`

Returns all attendance records for a student within a date range.

**Authorization:**
- `owner`, `admin`: any student in the school
- `teacher`: only students in their classes
- `guardian`: 403 (deferred)
- `viewer`: 403

### Update attendance: `PATCH /api/v1/attendance/:id`

**Authorization:** `rbac.RequireTeacher` — only the recording teacher can update, and only within a grace period (e.g. same day).

## Authorization matrix by role

| Action | Owner | Admin | Teacher | Viewer | Guardian |
|--------|-------|-------|---------|--------|--------|
| List attendance | Yes | Yes | Own classes only | No | No |
| Record attendance | Yes | Yes | Own classes only | No | No |
| View student history | Yes | Yes | Own classes only | No | No |

## Business rules

1. **One record per student per day.** `UNIQUE (student_id, attendance_date)` prevents duplicate entries for the same day.
2. **Teacher must be assigned to the class.** A teacher can only record attendance for classes they are assigned to teach.
3. **Date defaults to today.** If `attendance_date` is not provided, it defaults to the current date. Future dates are not allowed.
4. **Status values.** Only `present`, `absent`, `late`, `excused` are valid.
5. **Child privacy.** Attendance data is protected under ADR-0017. Guardians can view attendance for their linked children in a future release (not MVP).
6. **No bulk delete.** Attendance records are never deleted; errors are corrected by updating the existing record.

## Tests required

| Test type | What to verify |
|-----------|----------------|
| Unit | Teacher can record attendance for their class |
| Unit | Teacher cannot record attendance for a class they don't teach (403) |
| Unit | Duplicate attendance for same student + date returns 400 |
| Unit | Invalid status value returns 400 |
| Unit | Viewer cannot access attendance (403) |
| Unit | Guardian cannot access attendance (403) |
| Integration | GET `/api/v1/attendance` returns records for the active school |

## Acceptance criteria

Given a teacher records attendance:
- When the teacher is assigned to Class "Grade 4A", then attendance records can be created for students enrolled in "Grade 4A".
- When the teacher is not assigned to the class, then a 403 error is returned.
- When a record already exists for the student on that date, then the existing record is updated (upsert behavior).

Given a viewer attempts to view attendance:
- When authenticated as a viewer, then a 403 error is returned.

## Open questions

- Is there a grace period for correcting attendance records (e.g. same day only)?
- Should guardians receive notifications when their child is marked absent?
- Can attendance be recorded for future dates?

## Links

- Glossary: `specs/glossary.md`
- RBAC: `docs/adr/0019-rbac-authorization.md`
- Role specs: `specs/034-owner-role.md` through `specs/038-guardian-role.md`
- Attendance tracking: `docs/adr/0012-attendance-tracking.md`
- Data protection: `docs/adr/0017-data-protection-child-privacy.md`
- Students management: `specs/041-students-management.md`
- Teachers management: `specs/042-teachers-management.md`
- Classes & streams: `specs/043-classes-streams.md`
