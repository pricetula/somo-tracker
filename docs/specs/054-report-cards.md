# SPEC-054: Report Cards & Transcripts API

Endpoint: `METHOD /api/v1/report-cards/...`

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-054 |
| title | Report Cards & Transcripts API |
| status | draft |
| depends_on | specs/glossary.md, specs/046-assessments-grading.md, specs/041-students-management.md, specs/044-academic-years-terms.md, ADR-0034 |
| api_endpoint | Various `/api/v1/report-cards/*` |
| owner | backend | frontend |

## Summary

Defines the API for generating report cards and student transcripts. Report cards calculate
term averages per subject, derive grades from the school's active grading scale bands, and
optionally include class rank and teacher comments. Transcripts provide cumulative academic
records across multiple terms and years.

## Report Card Templates

### List Templates
```
GET /api/v1/report-cards/templates
```

| Query Param | Type | Required | Notes |
|-------------|------|----------|-------|
| school_id | uuid | Yes | |
| is_active | boolean | No | |

### Create Template
```
POST /api/v1/report-cards/templates
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| school_id | uuid | Yes | |
| name | string | Yes | e.g. "CBC Term Report" |
| education_level_id | uuid | Yes | |
| include_rank | boolean | No | Default false |
| include_teacher_comments | boolean | No | Default false |
| include_attendance_summary | boolean | No | Default false |
| grading_scale_id | uuid | Yes | References school_grading_scales |
| is_default | boolean | No | Default false |

## Report Card Generation

### Generate Report Cards
```
POST /api/v1/report-cards/generate
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| school_id | uuid | Yes | |
| template_id | uuid | Yes | |
| academic_term_id | uuid | Yes | |
| class_id | uuid | No | If omitted, generates for whole school |

Returns a `report_card_generations` record with `status: pending`. Generation is asynchronous.

### Get Generation Status
```
GET /api/v1/report-cards/generations/{id}
```

Returns status (`pending`, `completed`, `failed`), `pdf_path`, and `error_message`.

### Download PDF
```
GET /api/v1/report-cards/generations/{id}/pdf
```
Returns the generated PDF file (Content-Type: application/pdf).

### View Student Report Card
```
GET /api/v1/students/{studentId}/report-card
```

| Query Param | Type | Required | Notes |
|-------------|------|----------|-------|
| academic_term_id | uuid | Yes | |
| school_id | uuid | Yes | |

## Transcripts

### View Student Transcript
```
GET /api/v1/students/{studentId}/transcript
```

| Query Param | Type | Required | Notes |
|-------------|------|----------|-------|
| school_id | uuid | Yes | |

Returns cumulative academic record across all years and terms.

### Download Transcript PDF
```
GET /api/v1/students/{studentId}/transcript/pdf
```

## Business Rules

1. Report card generation is asynchronous — returns immediately with `status: pending`.
2. Grade is derived from the school's active `school_grading_bands` based on the term average score.
3. Term average = average of all assessment scores for that subject in the term.
4. Rank is calculated within a class by total term average (standard competition ranking).
5. Teacher comments are stored per subject per student on the report card entry.
6. Transcripts store cumulative data — derived grades are snapshotted at generation time
   to prevent historical inconsistency if grading scales change.
7. All report card data is scoped by `school_id` for multi-tenancy.

## Tests Required

| Test type | What to verify |
|-----------|----------------|
| Unit | Grade derivation from grading bands |
| Unit | Rank calculation with ties |
| Integration | Report card generation creates entries with correct grades |
| Integration | PDF generation completes and returns file |
| Contract | 400 if grading_scale_id does not belong to school |
| Contract | 403 if user lacks access to school |

## Acceptance Criteria

Given a school has assessments entered for a term
When a report card is generated for a class
Then each student receives a report card entry per subject
And the grade is derived from the school's active grading scale bands
And the PDF is generated and downloadable
And historical report cards remain consistent if grading scales change

## Open Questions

- Should report card generation support weighted assessment types (e.g., exams worth 60%, quizzes 40%)?
- Should attendance summary be calculated from `attendance_records`?
- Should transcript PDFs be stored in object storage or local filesystem?

## Links

- Architecture: `docs/adr/0034-report-cards-transcripts.md`
- Assessments: `docs/specs/046-assessments-grading.md`
- Students: `docs/specs/041-students-management.md`
- Grading scales: `docs/specs/006-education-system-configuration.md`