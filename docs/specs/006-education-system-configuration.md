# SPEC-006: Multi-Country Education System Configuration

Endpoint: N/A (domain configuration domain)

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-006 |
| title | Multi-Country Education System Configuration |
| status | proposed |
| depends_on | specs/glossary.md, docs/adr/0020-education-configuration-migrations-seeding.md |
| api_endpoint | N/A (backend domain configuration) |
| owner | backend |

## Summary

Somotracker must support the current primary-to-high-school education structures of Kenya, Rwanda, Tanzania, and Uganda within a single codebase. Instead of hardcoding country-specific grades, terms, or subjects, the system uses **table-driven configuration**:

- **Global seed data** (countries, education systems, levels, grading scales/bands, subjects, topics, sub_topics) is seeded on server start and is not owned by any school.
- **Per-school seed data** (curriculum, grade years, subjects, academic periods, streams, classes) is generated when a school is created, based on the education system the school selects.
- All configuration uses **normalized relational rows**. JSONB is strictly prohibited.
- Scope is **primary to high school only**. Early childhood and tertiary are out of scope.
- No cross-border student transfers or certificate equivalency are supported.
- Language of instruction defaults to English; schools may override.
- Assessments are local and teacher-entered only. No integration with national exam boards (KNEC, NESA, NECTA, UNEB, etc.).
- Grade placement is by level. Age is informational only and never affects placement decisions.

## Global Configuration (seeded on server start)

These tables are managed at the platform level and apply across all schools.

### `countries`

Registry of active countries.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| name | TEXT | e.g. Kenya, Rwanda, Tanzania, Uganda |
| code | TEXT | ISO-like code, unique |

### `education_systems`

One row per country representing its **current** education system. Legacy systems (e.g. Kenya 8-4-4) are not modeled.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| country_id | UUID | References `countries.id` |
| name | TEXT | e.g. "CBC", "9-Year Basic", "7-4-2-3", "7-4-2" |

### `education_levels`

Concrete levels scoped to a specific education system. Each level spans a configurable number of years.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| education_system_id | UUID | References `education_systems.id` |
| name | TEXT | e.g. "Early Years", "Lower Primary", "Upper Primary", "Junior Secondary", "Senior Secondary" |
| sort_order | INT | Ordering within the system |
| year_count | INT | Number of years this level spans |

### `grading_scales`

Default grading scale definition, scoped to an education system. When `school_id` is NULL, it is a system-level default; when set, it is a school-specific override.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| education_system_id | UUID | References `education_systems.id` |
| school_id | UUID | References `schools.id`; NULL for system-level default |
| name | TEXT | e.g. "CBC Default Grading Scale" |
| is_default | BOOL | Whether this is the system default |

### `grading_bands`

Individual grade bands within a scale. Supports both percentage-based and rubric-based grading.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| grading_scale_id | UUID | References `grading_scales.id` |
| grade | TEXT | e.g. "A", "B", "C" |
| scale_type | TEXT | `percentage` or `rubric`. Default `percentage`. |
| rubric_level | TEXT | When `scale_type='rubric'`: e.g. `EE1`, `ME1`. NULL for percentage scales. |
| min_score | DECIMAL | Inclusive lower bound |
| max_score | DECIMAL | Inclusive upper bound |
| sort_order | INT | Ordering within the scale |

### `subjects`

Default subject catalog per education system per level.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| education_system_id | UUID | References `education_systems.id` |
| education_level_id | UUID | References `education_levels.id` |
| code | TEXT | e.g. "MATH_G1", "ENG_G4" |
| name | TEXT | e.g. "Mathematical Activities", "English" |
| is_compulsory_default | BOOL | System-level default for compulsory flag |

### `topics`

Topics (strands) within a subject.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| subject_id | UUID | References `subjects.id` |
| name | TEXT | e.g. "Numbers", "Biology" |
| sort_order | INT | Ordering within the subject |

### `sub_topics`

Sub-topics (sub-strands) within a topic.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| topic_id | UUID | References `topics.id` |
| name | TEXT | e.g. "Number Concept", "Cell Biology" |
| sort_order | INT | Ordering within the topic |

---

## School-Level Configuration (seeded when a school is created)

When a new school is created, it selects an `education_system_id`. The system then seeds the school-specific configuration tables based on that education system's defaults. A school admin may later override these settings.

### `schools`

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| name | TEXT | School name |
| registration_number | TEXT | Local registration identifier |
| country_id | UUID | References `countries.id` |
| education_system_id | UUID | References `education_systems.id` (selected at creation) |
| school_type | TEXT | e.g. "public", "private", "boarding", "day" |
| language_of_instruction | TEXT | Override of system default; defaults to system default |

### `school_subjects`

Subjects available at this school, per level. Seeded from `subjects`; school admin may mark compulsory/optional or deactivate subjects.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools.id` |
| education_level_id | UUID | References `education_levels.id` |
| code | TEXT | e.g. "MATH_G1" |
| name | TEXT | e.g. "Mathematical Activities" |
| is_compulsory | BOOL | Per-school override of system default |
| is_active | BOOL | Whether the school offers this subject |

### `academic_years`

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools.id` |
| year_label | TEXT | e.g. "2025", "2026" |
| start_date | DATE | Academic year start |
| end_date | DATE | Academic year end |
| is_active | BOOL | Current active year |

### `academic_terms`

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools.id` |
| academic_year_id | UUID | References `academic_years.id` |
| term_name | TEXT | e.g. "Term 1" |
| start_date | DATE | Term start date (school-set) |
| end_date | DATE | Term end date (school-set) |
| sort_order | INT | Order within the year |

### `grade_years`

Concrete grade/year names within a level for this school. Seeded from `education_levels.year_count`; e.g. "Grade 1", "PP1", "Standard 1", "Form 1".

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools.id` |
| education_level_id | UUID | References `education_levels.id` |
| grade_name | TEXT | Local name: "Grade 4", "PP2", "Standard 4", "S1" |
| grade_number | INT | Numeric sequence within the level |
| is_active | BOOL | Whether this grade year is offered |

### `school_grading_scales`

School-specific override of the education system default grading scale. Seeded when a school is created with an `education_system_id`; school admin may override grades/bands for their school only.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools.id` |
| education_system_id | UUID | References `education_systems.id` |
| name | TEXT | e.g. "School Default Grading Scale" |
| is_default | BOOL | Whether this is the school's default scale |
| is_active | BOOL | Whether this scale is active |

### `school_grading_bands`

School-specific grade bands within a school grading scale. Supports both percentage-based and rubric-based grading. Normalized rows only — no JSONB.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_grading_scale_id | UUID | References `school_grading_scales.id` |
| grade | TEXT | e.g. "A", "B+", "EE1", "ME1" |
| scale_type | TEXT | `percentage` or `rubric`. Default `percentage`. |
| rubric_level | TEXT | When `scale_type='rubric'`: e.g. `EE1`, `ME1`. NULL for percentage scales. |
| min_score | DECIMAL | Inclusive lower bound |
| max_score | DECIMAL | Inclusive upper bound |
| sort_order | INT | Ordering within the scale |

---

### `streams`

A class/stream within a grade year (e.g. "Grade 4 East", "Form 2 Blue").

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools.id` |
| name | TEXT | e.g. "East", "Blue", "A" |
| sort_order | INT | Ordering within the school |
| is_active | BOOL | Whether this stream is offered |

### `classes`

Concrete classes combining a grade year and stream (e.g. "Grade 4A", "Class 4Yellow").

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools.id` |
| grade_year_id | UUID | References `grade_years.id` |
| stream_id | UUID | References `streams.id` |
| class_name | TEXT | e.g. "Grade 4A" |
| is_active | BOOL | Whether this class is offered |

---

## Shared Core Domain

### `teachers`

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools.id` |
| employee_number | TEXT | Unique within school |
| full_name | TEXT | |

### `students`

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools.id` |
| admission_number | TEXT | Unique within school |
| full_name | TEXT | |
| date_of_birth | DATE | **Informational only.** Never used for grade placement or level assignment. |

### `enrollments`

Links a student to a class for an academic year.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools.id` |
| student_id | UUID | References `students.id` |
| class_id | UUID | References `classes.id` |
| academic_year_id | UUID | References `academic_years.id` |
| status | TEXT | e.g. "active", "withdrawn", "transferred", "completed" |

---

## Local Assessments (teacher-entered, no external APIs)

### `assessment_types`

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| name | TEXT | e.g. "Quiz", "Term Exam", "Final Year Exam" |

### `assessments`

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools.id` |
| class_id | UUID | References `classes.id` |
| subject_id | UUID | References `school_subjects.id` |
| assessment_type_id | UUID | References `assessment_types.id` |
| academic_term_id | UUID | References `academic_terms.id` |
| title | TEXT | e.g. "Mid-Term Mathematics" |
| max_score | DECIMAL | |
| date_assessed | DATE | |
| created_by_teacher_id | UUID | References `teachers.id` |

### `assessment_results`

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools.id` |
| assessment_id | UUID | References `assessments.id` |
| student_id | UUID | References `students.id` |
| score | DECIMAL | Raw score obtained |
| grade | TEXT | Derived from school's active grading scale bands |
| entered_by_teacher_id | UUID | References `teachers.id` |
| entered_at | TIMESTAMPTZ | |

No `external_exam_board` or `national_results_api` tables exist per scope constraints.

---

## Business Rules

1. **Single education system per school.** A school adopts exactly one education system at creation. Changing it later is a data migration, not a toggle.
2. **School-level overrides.** Grading scales, subjects (compulsory/optional), term dates, and language of instruction are configurable per school after creation.
3. **Normalized relationships only.** All grading scales, bands, subjects, topics, sub_topics, terms, and grade years are stored as normalized rows with foreign keys. JSONB is not used for configuration data.
4. **Primary to high school only.** Configuration covers Early Years through Senior Secondary levels only.
5. **No cross-border transfers.** Students and schools belong to one country context. No equivalency or migration logic between Kenyan, Rwandan, Tanzanian, or Ugandan certificates.
6. **English default.** Language of instruction defaults to the education system default (English). Schools may override.
7. **Age is informational.** `students.date_of_birth` is stored but never used to determine grade level, stream assignment, or progression.
8. **Manual assessments only.** Quizzes, term exams, and final-year results are created and scored by teachers within the school. No API integration with national examination bodies.
9. **Seeding on school creation.** When a school is created with an `education_system_id`, the system automatically inserts rows into `grade_years`, `school_subjects`, `streams`, `classes`, `academic_years`, and `academic_terms` (defaults), which the school admin may then edit.

---

## Acceptance Criteria

Given a super-admin creates a school and selects the Kenyan CBC education system:
- When the school is saved, then `school_subjects` contains CBC subjects for the primary level (seeded from system defaults).
- When the school is saved, then `grade_years` contains grade levels for Primary, Lower Secondary, Upper Secondary (based on `year_count` per level).
- When the school is saved, then `academic_years` and `academic_terms` contain default year and term structure.
- When a school admin edits a subject's `is_compulsory` flag, then the change persists for that school only and does not affect other schools using the same education system.

Given a teacher creates a quiz for Class "Grade 4A":
- When the teacher enters scores for each student, then `assessment_results` stores the raw score and the derived grade based on the school's active grading scale bands.
- When the teacher views the results, then grades are displayed per the school's configured scale (not another country's scale).

Given a student record with a date of birth:
- When the student is enrolled in a class, then the date of birth is stored but does not influence which class or grade year the student may join.

---

## Open Questions

1. **Changing education systems:** If a school wants to switch education systems after creation, is that supported as a data migration, or must a new school be created?
2. **Promotion workflow:** Who triggers end-of-year promotion (class teacher, headteacher, system admin)? Is there a formal "close academic year" process?
3. **Grading scale migration:** If a school changes its active grading scale mid-year, are historical results recalculated or left with the original grade letter?
4. **Per-school grading scale behavior:** `school_grading_scales` and `school_grading_bands` are
   implemented. The remaining implementation requirement is fully idempotent conflict-safe seeding
   and canonical missing-configuration errors, as defined by SPEC-019.

---

## Links

- Glossary: `docs/specs/glossary.md`
- Auth flow: `docs/auth-flow.md`
- Auth architecture: `docs/adr/0001-authentication-architecture.md`
- Session management: `docs/adr/0003-session-management.md`
- Attendance tracking: `docs/adr/0012-attendance-tracking.md`
- Guardian management: `docs/adr/0013-guardian-management.md`
- Teacher qualifications: `docs/adr/0014-teacher-qualification-subject-assignment.md`
- Offline-first sync: `docs/adr/0015-offline-first-sync.md`
- Simple report cards: `docs/adr/0016-simple-report-cards.md`
- Data protection & child privacy: `docs/adr/0017-data-protection-child-privacy.md`
- Fees & payments (deferred): `docs/adr/0018-fees-payments-deferred.md`
- Migrations & seeding: `docs/adr/0020-education-configuration-migrations-seeding.md`
