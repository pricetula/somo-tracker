# ADR-0034: Report Cards & Transcripts

## Metadata

| Field | Value |
|-------|-------|
| id | ADR-0034 |
| title | Report Cards & Transcripts |
| status | proposed |
| date | 2026-12-22 |
| author | product, backend |
| deciders | product, backend, frontend |
| relates_to | ADR-0016, SPEC-046, SPEC-041, SPEC-044, SPEC-006 |

## Status

proposed

## Context

Somotracker stores assessment results (`assessment_results` with `score` and `grade`), but has **no
report card or transcript generation capability**. ADR-0016 defers report cards as a future
release, but this is a core deliverable that parents and schools expect from any school
management system.

Report cards need:
- Term average calculation per subject (weighted or simple average).
- Grade derivation from the school's active grading scale bands.
- Class rank or grade-level rank.
- Teacher comments per subject.
- PDF generation for printing/distribution.
- Transcript (multi-term cumulative record) for student transfers or leaving certificates.

## Decision

Adopt a report card and transcript module with the following domain model:

### New Tables

**`report_card_templates`** — Defines the layout and calculation rules for report cards.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools(id)` |
| name | TEXT | e.g. "CBC Term Report", "KCPE-style Report" |
| education_level_id | UUID | References `education_levels(id)` |
| include_rank | BOOL | Whether to include class/grade rank |
| include_teacher_comments | BOOL | Whether to include teacher comments |
| include_attendance_summary | BOOL | Whether to include attendance stats |
| grading_scale_id | UUID | References `school_grading_scales(id)` |
| is_default | BOOL | Whether this is the school's default template |
| is_active | BOOL | |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | |

**`report_card_generations`** — Records each report card generation job.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools(id)` |
| template_id | UUID | References `report_card_templates(id)` |
| academic_term_id | UUID | References `academic_terms(id)` |
| class_id | UUID | References `classes(id)` (NULL = whole school) |
| status | TEXT | `pending`, `completed`, `failed` |
| generated_by | UUID | References `users(id)` |
| generated_at | TIMESTAMPTZ | |
| pdf_path | TEXT | Storage path for generated PDF |
| error_message | TEXT | If generation failed |

**`report_card_entries`** — Individual subject results on a report card.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| generation_id | UUID | References `report_card_generations(id)` |
| student_id | UUID | References `students(id)` |
| subject_id | UUID | References `school_subjects(id)` |
| score | DECIMAL | The student's score for the term |
| grade | TEXT | Derived from grading scale bands |
| rank | INT | Class/grade rank for this subject (optional) |
| teacher_comment | TEXT | Teacher's comment |
| created_at | TIMESTAMPTZ | |

**`student_transcripts`** — Cumulative academic record for a student.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| student_id | UUID | References `students(id)` |
| school_id | UUID | References `schools(id)` |
| academic_year_id | UUID | References `academic_years(id)` |
| overall_grade | TEXT | Cumulative grade for the year |
| promotion_status | TEXT | `promoted`, `retained`, `transferred`, `completed` |
| issued_at | TIMESTAMPTZ | |
| issued_by | UUID | References `users(id)` |
| pdf_path | TEXT | |

### Calculation Rules

1. **Term average per subject**: Average of all assessment scores for that subject in the term,
   weighted by assessment type if weights are configured (future enhancement).

2. **Grade derivation**: Look up the score in the school's active `school_grading_bands`
   to derive the letter grade (e.g., "A", "B+", "EE1").

3. **Rank**: Rank students within a class by total score or average grade. Ties handled with
   standard competition ranking (1, 2, 2, 4).

4. **Transcript**: Cumulative record across all terms and years a student attended the school.

### API Surface

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/api/v1/report-cards/templates` | GET/POST | Manage report card templates |
| `/api/v1/report-cards/templates/{id}` | GET/PUT/DELETE | Single template |
| `/api/v1/report-cards/generate` | POST | Trigger report card generation |
| `/api/v1/report-cards/generations/{id}` | GET | Check generation status |
| `/api/v1/report-cards/generations/{id}/pdf` | GET | Download generated PDF |
| `/api/v1/students/{id}/report-card` | GET | View a student's report card |
| `/api/v1/students/{id}/transcript` | GET | View/download a student's transcript |

## Alternatives Considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| No report cards (deferred) | Ships faster | Core SMS gap; parents expect report cards | Rejected — essential feature |
| Simple CSV export | Easy to implement | Not printable; no grade calculation | Rejected — insufficient |
| Full PDF + rank + transcript (chosen) | Complete solution | PDF generation complexity; rank calculation | Accepted — required for SMS |

## Consequences

### Positive

- Schools can generate and distribute formal report cards.
- Students have cumulative transcripts for transfers.
- Grade calculation is consistent with the school's configured grading scale.
- Multi-tenancy preserved via `school_id` on all tables.

### Negative

- PDF generation requires a library (e.g., `gofpdf`, `unipdf`) or external service.
- Rank calculation requires scanning all students in a class — potential performance concern
  for large classes.
- Teacher comments add UI complexity for bulk entry.

### Neutral / Risks

- Report card generation is compute-intensive; should be asynchronous (job queue).
- PDF storage requires object storage or local filesystem with backup.
- Mid-year grade scale changes could make historical report cards inconsistent (store derived
  grade at generation time to avoid this).

## Links

- Report cards deferred: `docs/adr/0016-simple-report-cards.md`
- Assessments & grading: `docs/specs/046-assessments-grading.md`
- Students: `docs/specs/041-students-management.md`
- Academic years/terms: `docs/specs/044-academic-years-terms.md`
- Grading scales/bands: `docs/specs/006-education-system-configuration.md`