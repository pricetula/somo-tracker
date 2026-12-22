# SPEC-051: Report Cards (Deferred)

Endpoint: N/A (deferred to future release)

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-051 |
| title | Report Cards |
| status | draft |
| depends_on | specs/glossary.md, specs/034-owner-role.md, specs/035-admin-role.md, specs/036-teacher-role.md, specs/037-viewer-role.md, specs/038-guardian-role.md, specs/046-assessments-grading.md, ADR-0016 (simple-report-cards), ADR-0017 (data-protection-child-privacy) |
| api_endpoint | N/A (deferred) |
| owner | product |

## Summary

Report cards are **deferred to a future release** per ADR-0016. This spec documents the intended behavior so it can be implemented later without redesign. Report cards aggregate assessment results and attendance for a student over a term or academic year, producing a printable/PDF document with grades per subject, class position, and teacher comments. Guardians can view report cards for their linked children.

## Intended entities

### `report_cards`

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| student_id | UUID | FK → students.id |
| academic_term_id | UUID | FK → academic_terms.id |
| academic_year_id | UUID | FK → academic_years.id |
| class_position | INT | Rank within class |
| total_students | INT | Class size |
| comment | TEXT | Teacher comment |
| generated_at | TIMESTAMPTZ | When generated |
| generated_by_teacher_id | UUID | FK → teachers.id |

### `report_card_subjects`

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| report_card_id | UUID | FK → report_cards.id |
| subject_id | UUID | FK → school_subjects.id |
| score | DECIMAL | Term aggregate score |
| grade | TEXT | Derived grade |
| comment | TEXT | Subject-specific comment |

## Intended authorization

| Action | Owner | Admin | Teacher | Viewer | Guardian |
|--------|-------|-------|---------|--------|--------|
| Generate report card | Yes | Yes | Yes (own classes) | No | No |
| View report card | Yes | Yes | Yes (own classes) | Yes | Linked children only |
| Download PDF | Yes | Yes | Yes (own classes) | Yes | Linked children only |

## Business rules

1. **Generated at term end.** Report cards are generated after all assessments for a term are entered and attendance is finalized.
2. **Class position.** Rank is computed from aggregate scores across all subjects.
3. **Guardian access.** Guardians can view report cards for their linked children only (requires guardian login, SPEC-038).
4. **No editing.** Once generated, report cards are immutable records of a term's performance.

## Tests required

| Test type | What to verify |
|-----------|----------------|
| Unit | Owner/admin/teacher can generate a report card for a completed term |
| Unit | Viewer can view report cards for students in their school |
| Unit | Guardian can view report cards for linked children only |
| Unit | Teacher cannot generate report cards for classes they don't teach (403) |
| Integration | Report card PDF is generated with correct grades and class position |

## Acceptance criteria

Given all assessments for a term are entered:
- When a teacher generates a report card, then all students in the class have a report card with grades per subject.
- When the report card is generated, then the class position is computed correctly.

Given a guardian logs in:
- When the guardian views report cards, then only report cards for their linked children are returned.

## Open questions

- Are report cards generated automatically at term end, or manually by a teacher?
- Can report cards be regenerated after errors are corrected?
- Is the PDF generated server-side or client-side?

## Links

- Glossary: `specs/glossary.md`
- Simple report cards: `docs/adr/0016-simple-report-cards.md`
- Data protection: `docs/adr/0017-data-protection-child-privacy.md`
- Assessments & grading: `specs/046-assessments-grading.md`
- Students management: `specs/041-students-management.md`
- Guardian role: `specs/038-guardian-role.md`
