# SPEC-046: Assessments & Grading

Endpoint: Role-scoped under `/api/v1/assessments`, `/api/v1/assessment-results`

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-046 |
| title | Assessments & Grading |
| status | draft |
| depends_on | specs/glossary.md, specs/034-owner-role.md, specs/035-admin-role.md, specs/036-teacher-role.md, specs/041-students-management.md, specs/042-teachers-management.md, specs/043-classes-streams.md, specs/044-academic-years-terms.md, specs/045-subjects-curriculum.md, ADR-0010 (local-assessments-only), ADR-0016 (simple-report-cards) |
| api_endpoint | `GET/POST/PATCH /api/v1/assessments`, `GET /api/v1/assessments/:id`, `POST/PATCH /api/v1/assessment-results`, `GET /api/v1/assessment-results?assessment_id=` |
| owner | fullstack |

## Summary

Assessments are teacher-created evaluations for a class, subject, and term. Each assessment has a max score and a date. Assessment results record each student's raw score and derived grade based on the school's active grading scale bands. All assessments are local and teacher-entered — there is no integration with national examination boards (KNEC, NESA, NECTA, UNEB, etc.) per ADR-0010 scope constraints.

## Entities

### `assessment_types`

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| name | TEXT | NOT NULL | e.g. "Quiz", "Term Exam", "Final Year Exam", "CAT" |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |
| updated_at | TIMESTAMPTZ | NOT NULL | Default now() |

### `assessments`

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| school_id | UUID | NOT NULL | FK → schools.id |
| class_id | UUID | NOT NULL | FK → classes.id |
| subject_id | UUID | NOT NULL | FK → school_subjects.id |
| assessment_type_id | UUID | NOT NULL | FK → assessment_types.id |
| academic_term_id | UUID | NOT NULL | FK → academic_terms.id |
| title | TEXT | NOT NULL | e.g. "Mid-Term Mathematics" |
| max_score | DECIMAL | NOT NULL | Must be > 0 |
| date_assessed | DATE | NOT NULL | |
| created_by_teacher_id | UUID | NOT NULL | FK → teachers.id |
| created_at | TIMESTAMPTZ | NOT NULL | Default now() |
| updated_at | TIMESTAMPTZ | NOT NULL | Default now() |

### `assessment_results`

| Column | Type | Null | Notes |
|--------|------|------|-------|
| id | UUID | NOT NULL | Primary key, uuidv7 |
| school_id | UUID | NOT NULL | FK → schools.id |
| assessment_id | UUID | NOT NULL | FK → assessments.id |
| student_id | UUID | NOT NULL | FK → students.id |
| score | DECIMAL | NOT NULL | Must be >= 0 |
| grade | TEXT | NULL | Derived from school's active grading scale bands |
| entered_by_teacher_id | UUID | NOT NULL | FK → teachers.id |
| entered_at | TIMESTAMPTZ | NOT NULL | Default now() |
| updated_at | TIMESTAMPTZ | NOT NULL | Default now() |

## Endpoints

### List assessments: `GET /api/v1/assessments`

Query params: `class_id`, `subject_id`, `assessment_type_id`, `academic_term_id`, `cursor`, `limit`

**Authorization:**
- `owner`, `admin`: all assessments in the school
- `teacher`: only assessments they created, or assessments for classes they teach
- `viewer`: 403 — viewers cannot see assessments
- `guardian`: 403 — guardians cannot see assessments (deferred to report cards)

### Create assessment: `POST /api/v1/assessments`

| Body field | Type | Required | Notes |
|------------|------|----------|-------|
| class_id | UUID | Yes | Must belong to same school |
| subject_id | UUID | Yes | Must be active at school |
| assessment_type_id | UUID | Yes | |
| academic_term_id | UUID | Yes | Must belong to active year |
| title | string | Yes | |
| max_score | decimal | Yes | Must be > 0 |
| date_assessed | date | Yes | |

**Authorization:** `rbac.RequireTeacher` — the creating teacher must be qualified for the subject at the class's level (per `teacher_qualifications`).

### Get assessment detail: `GET /api/v1/assessments/:id`

**Authorization:** Same scoping as list — owner/admin see all; teacher sees only their own or classes they teach.

### Update assessment: `PATCH /api/v1/assessments/:id`

**Authorization:** `rbac.RequireTeacher` — only the creating teacher can update. Cannot update after results have been entered (to preserve score integrity).

### List assessment results: `GET /api/v1/assessment-results`

Query params: `assessment_id`, `student_id`, `cursor`, `limit`

**Authorization:**
- `owner`, `admin`: all results in the school
- `teacher`: results for assessments they created or classes they teach
- `viewer`: 403
- `guardian`: 403 (deferred to report cards)

### Enter/update result: `POST /api/v1/assessment-results`

| Body field | Type | Required | Notes |
|------------|------|----------|-------|
| assessment_id | UUID | Yes | |
| student_id | UUID | Yes | Must be enrolled in the assessment's class |
| score | decimal | Yes | Must be >= 0 and <= assessment.max_score |

**Authorization:** `rbac.RequireTeacher` — the entering teacher must be the assessment creator or a teacher of the class.

**Business rule:** `UNIQUE (assessment_id, student_id)` — one result per student per assessment. Re-submission updates the existing result.

## Authorization matrix by role

| Action | Owner | Admin | Teacher | Viewer | Guardian |
|--------|-------|-------|---------|--------|--------|
| List assessments | Yes | Yes | Own + own classes | No | No |
| Create assessment | Yes | Yes | Yes (qualified subject only) | No | No |
| Update assessment | Yes | Yes | Own only, before results | No | No |
| List results | Yes | Yes | Own + own classes | No | No |
| Enter result | Yes | Yes | Own + own classes | No | No |

## Business rules

1. **Local assessments only.** All assessments are created and scored by teachers within the school. No external exam board integration (ADR-0010).
2. **Teacher qualification required.** A teacher can only create assessments for subjects and levels they are qualified to teach (per `teacher_qualifications`).
3. **One result per student per assessment.** `UNIQUE (assessment_id, student_id)` prevents duplicate entries.
4. **Score validation.** `score >= 0` and `score <= assessment.max_score`.
5. **Grade derivation.** The `grade` field is automatically derived from the school's active grading scale bands (`school_grading_bands`) based on the score percentage.
6. **Result immutability after entry.** Once results exist for an assessment, the assessment's `max_score` and `title` cannot be changed (to preserve score integrity). Only the teacher who created the assessment can enter/update results.

## Tests required

| Test type | What to verify |
|-----------|----------------|
| Unit | Teacher can create an assessment for a qualified subject |
| Unit | Teacher cannot create an assessment for an unqualified subject (403) |
| Unit | Score above max_score returns 400 |
| Unit | Duplicate result for same student + assessment returns 400 |
| Unit | Viewer cannot access assessments (403) |
| Unit | Guardian cannot access assessments (403) |
| Integration | GET `/api/v1/assessments` returns assessments for the active school |
| Integration | Grade is derived from school's active grading scale bands |

## Acceptance criteria

Given a teacher creates an assessment:
- When the teacher is qualified for Mathematics at Grade 4, then the assessment is created for a Grade 4 class with Mathematics subject.
- When the teacher is not qualified for the subject, then a 403 error is returned.

Given a teacher enters a result:
- When the score is within [0, max_score], then the result is stored with the derived grade.
- When the score exceeds max_score, then a 400 error is returned.

Given a viewer attempts to view assessments:
- When authenticated as a viewer, then a 403 error is returned.

## Open questions

- Can results be entered after the term ends?
- Should assessment results be visible to guardians in MVP, or deferred to report cards?
- Can an assessment be deleted if no results have been entered?

## Links

- Glossary: `specs/glossary.md`
- RBAC: `docs/adr/0019-rbac-authorization.md`
- Role specs: `specs/034-owner-role.md` through `specs/038-guardian-role.md`
- Local assessments: `docs/adr/0010-local-assessments-only.md`
- Simple report cards: `docs/adr/0016-simple-report-cards.md`
- Students management: `specs/041-students-management.md`
- Teachers management: `specs/042-teachers-management.md`
- Subjects: `specs/045-subjects-curriculum.md`
- Report cards: `docs/adr/0034-report-cards-transcripts.md`, `docs/specs/054-report-cards.md`
