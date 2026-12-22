# SPEC-055: Student Promotion & Year-End Workflow API

Endpoint: `METHOD /api/v1/academic-years/{yearId}/...`

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-055 |
| title | Student Promotion & Year-End Workflow API |
| status | draft |
| depends_on | specs/glossary.md, specs/041-students-management.md, specs/043-classes-streams.md, specs/044-academic-years-terms.md, ADR-0035 |
| api_endpoint | Various `/api/v1/academic-years/*`, `/api/v1/student-promotions/*` |
| owner | backend | frontend |

## Summary

Defines the API for closing academic years, making promotion decisions, and creating
enrollments for the next academic year. Supports promoted, retained, transferred, and
completed student statuses.

## Close Academic Year
```
POST /api/v1/academic-years/{yearId}/close
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| school_id | uuid | Yes | Must match the year's school |

Closes an academic year, preventing further assessment/attendance entries. Returns an
`academic_year_close` record.

## Apply Promotion
```
POST /api/v1/academic-years/{yearId}/promote
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| school_id | uuid | Yes | |
| dry_run | boolean | No | If true, preview without applying |

Promotes all students in the closing academic year based on their assessment results.
Returns a summary of promotion decisions (counts by status).

## Student Promotions

### List Promotions
```
GET /api/v1/student-promotions
```

| Query Param | Type | Required | Notes |
|-------------|------|----------|-------|
| school_id | uuid | Yes | |
| promotion_status | string | No | Filter: promoted, retained, transferred, completed |
| from_academic_year_id | uuid | No | |

### Create Promotion Decision
```
POST /api/v1/student-promotions
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| school_id | uuid | Yes | |
| student_id | uuid | Yes | |
| from_academic_year_id | uuid | Yes | |
| from_class_id | uuid | Yes | |
| to_academic_year_id | uuid | Yes | |
| to_class_id | uuid | Yes | |
| promotion_status | string | Yes | promoted, retained, transferred, completed |
| reason | string | No | Required for retained/transferred |

### Update Promotion Decision
```
PUT /api/v1/student-promotions/{id}
```

### Delete Promotion Decision
```
DELETE /api/v1/student-promotions/{id}
```

### Student Promotion History
```
GET /api/v1/students/{studentId}/promotion-history
```
Returns all promotion decisions for a student across all years.

## Business Rules

1. An academic year must be closed before promotion can be applied.
2. Promotion decisions are idempotent — re-running does not duplicate enrollments.
3. Students with passing grades in all compulsory subjects → `promoted`.
4. Students failing compulsory subjects → `retained` (reason required).
5. Students leaving the school → `transferred` (reason required).
6. Students completing the final level → `completed`.
7. When promoted, a new enrollment is created for the target academic year and class;
   the old enrollment status changes to `completed`.
8. Promotion decisions can be manually overridden before being applied to enrollments.
9. All promotion data is scoped by `school_id` for multi-tenancy.

## Tests Required

| Test type | What to verify |
|-----------|----------------|
| Unit | Promotion logic classifies students correctly |
| Unit | Idempotency — re-promotion does not duplicate enrollments |
| Integration | Closing a year prevents new assessment entries |
| Integration | Applied promotion creates new enrollment records |
| Contract | 400 if promoting an open (not closed) academic year |
| Contract | 403 if user lacks access to the school |

## Acceptance Criteria

Given an academic year is closed with assessment results entered
When promotion is applied
Then each student receives a promotion decision (promoted/retained/transferred/completed)
And promoted students have new enrollment records for the next year
And re-applying promotion does not create duplicate enrollments
And promotion history is queryable per student

## Open Questions

- Should promotion support conditional promotion (promoted with remedial requirements)?
- Should there be a bulk approval UI for promotion decisions?
- How are mid-year transfers handled (student leaves mid-year, joins another school)?

## Links

- Architecture: `docs/adr/0035-student-promotion-workflow.md`
- Students: `docs/specs/041-students-management.md`
- Classes: `docs/specs/043-classes-streams.md`
- Academic years: `docs/specs/044-academic-years-terms.md`
- Assessments: `docs/specs/046-assessments-grading.md`