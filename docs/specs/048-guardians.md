# SPEC-048: Guardians

Endpoint: Role-scoped under `/api/v1/guardians`, `/api/v1/student-guardians`

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-048 |
| title | Guardians |
| status | draft |
| depends_on | specs/glossary.md, specs/034-owner-role.md, specs/035-admin-role.md, specs/038-guardian-role.md, specs/041-students-management.md, ADR-0013 (guardian management), ADR-0017 (data-protection-child-privacy) |
| api_endpoint | `GET/POST/PATCH /api/v1/guardians`, `GET /api/v1/guardians/:id`, `POST/PATCH/DELETE /api/v1/student-guardians` |
| owner | fullstack |

## Summary

Guardians are system users with OTP-based login who provide oversight of their linked student(s). Each guardian has both a system user account (role `guardian`, per SPEC-038) and a guardian contact record storing contact information (name, phone, email, relationship, address, emergency contact flag). The `student_guardians` table links students to guardians with a primary/secondary designation. Guardian contact records are managed by school admins and owners only.

## Entities

### `guardians`

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| school_id | UUID | NOT NULL | FK → schools.id |
| full_name | TEXT | NOT NULL | Guardian display name |
| phone | TEXT | NOT NULL | Primary contact number |
| email | TEXT | NULL | Optional email address |
| relationship | TEXT | NOT NULL | e.g. `father`, `mother`, `guardian`, `aunt`, `uncle` |
| address | TEXT | NULL | Mailing address |
| is_emergency_contact | BOOL | NOT NULL | Default false |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |
| updated_at | TIMESTAMPTZ | NOT NULL | Default now() |

### `student_guardians`

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| student_id | UUID | NOT NULL | FK → students.id |
| guardian_id | UUID | NOT NULL | FK → guardians.id |
| is_primary | BOOL | NOT NULL | Default false |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |

## Endpoints

### List guardians: `GET /api/v1/guardians`

Query params: `student_id`, `is_emergency_contact`, `cursor`, `limit`

**Authorization:** `rbac.RequireAdmin` — owners and admins only. Teachers, viewers, and guardians cannot list guardian contacts.

### Get guardian detail: `GET /api/v1/guardians/:id`

**Authorization:** `rbac.RequireAdmin`.

### Create guardian: `POST /api/v1/guardians`

| Body field | Type | Required | Notes |
|------------|------|----------|-------|
| full_name | string | Yes | |
| phone | string | Yes | Primary contact number |
| email | string | No | Optional |
| relationship | string | Yes | e.g. father, mother, guardian |
| address | string | No | |
| is_emergency_contact | boolean | No | Default false |

**Authorization:** `rbac.RequireAdmin`.

### Update guardian: `PATCH /api/v1/guardians/:id`

| Body field | Type | Required | Notes |
|------------|------|----------|-------|
| full_name | string | No | |
| phone | string | No | |
| email | string | No | |
| relationship | string | No | |
| address | string | No | |
| is_emergency_contact | boolean | No | |

**Authorization:** `rbac.RequireAdmin`.

### Link student to guardian: `POST /api/v1/student-guardians`

| Body field | Type | Required | Notes |
|------------|------|----------|-------|
| student_id | UUID | Yes | Must belong to same school |
| guardian_id | UUID | Yes | Must belong to same school |
| is_primary | boolean | No | Default false |

**Authorization:** `rbac.RequireAdmin`.

**Business rule:** `UNIQUE (student_id, guardian_id)` — a student-guardian pair can only be linked once.

### Unlink student from guardian: `DELETE /api/v1/student-guardians/:id`

**Authorization:** `rbac.RequireAdmin`.

## Authorization matrix by role

| Action | Owner | Admin | Teacher | Viewer | Guardian |
|--------|-------|-------|---------|--------|--------|
| List guardians | Yes | Yes | No | No | No |
| Create guardian | Yes | Yes | No | No | No |
| Update guardian | Yes | Yes | No | No | No |
| Link student-guardian | Yes | Yes | No | No | No |
| Unlink student-guardian | Yes | Yes | No | No | No |

## Business rules

1. **Guardians are system users.** Each guardian has a system user account with role `guardian` and OTP-based login (per SPEC-038). The guardian contact record stores additional contact details.
2. **Multiple guardians per student.** A student may have multiple guardians (e.g. mother, father, grandmother).
3. **Primary guardian flag.** `is_primary` designates the primary contact for communications.
4. **Emergency contact flag.** `is_emergency_contact` identifies guardians to contact in emergencies.
5. **School-scoped.** Guardians belong to a school and cannot be shared across schools.

## Tests required

| Test type | What to verify |
|-----------|----------------|
| Unit | Admin can create a guardian contact record |
| Unit | Admin can link a student to a guardian |
| Unit | Duplicate student-guardian link returns 400 |
| Unit | Teacher cannot list guardians (403) |
| Unit | Viewer cannot list guardians (403) |
| Unit | Guardian cannot list guardian contacts (403) |
| Integration | GET `/api/v1/guardians` returns guardians for the active school |

## Acceptance criteria

Given a school admin creates a guardian contact record:
- When all required fields are provided, then the guardian record is created and linked to the school.
- When the guardian is linked to a student via `student_guardians`, then the relationship is stored with `is_primary` flag.

Given a teacher attempts to list guardians:
- When authenticated as a teacher, then a 403 error is returned.

## Open questions

- Can a guardian be linked to students at multiple schools?
- Should guardians receive SMS/email notifications for absences or emergencies?
- Is the guardian contact record created automatically when a guardian system user is created, or separately by an admin?

## Links

- Glossary: `specs/glossary.md`
- RBAC: `docs/adr/0019-rbac-authorization.md`
- Role specs: `specs/034-owner-role.md` through `specs/038-guardian-role.md`
- Guardian management: `docs/adr/0013-guardian-management.md`
- Data protection: `docs/adr/0017-data-protection-child-privacy.md`
- Students management: `specs/041-students-management.md`
- Guardian role: `specs/038-guardian-role.md`
