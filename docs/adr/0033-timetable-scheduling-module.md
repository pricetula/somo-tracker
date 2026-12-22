# ADR-0033: Timetable & Scheduling Module

## Metadata

| Field | Value |
|-------|-------|
| id | ADR-0033 |
| title | Timetable & Scheduling Module |
| status | proposed |
| date | 2026-12-22 |
| author | product, backend |
| deciders | product, backend, frontend |
| relates_to | SPEC-043, SPEC-046, ADR-0002, SPEC-006 |

## Status

proposed

## Context

Somotracker currently models classes, streams, grade years, subjects, and teachers, but has **no
timetable or scheduling module**. Schools cannot answer basic operational questions:

- Which teacher is teaching which subject in which class right now?
- What is a student's daily schedule?
- What is a teacher's weekly workload (periods per week)?
- Which room is a class assigned to?

Every school management system (PowerSchool, Infinite Campus, Canvas, Toddle, ManageBAC)
includes timetable/scheduling as a core module. Without it, Somotracker is an assessment and
attendance tracking tool, not a complete school management system.

## Decision

Adopt a timetable and scheduling module with the following domain model:

### New Tables

**`periods`** — Defines the periods in a school day (e.g., Period 1: 8:00–8:45, Period 2: 8:50–9:35).

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools(id)` |
| name | TEXT | e.g. "Period 1", "Morning Assembly", "Break" |
| start_time | TIME | Period start time |
| end_time | TIME | Period end time |
| sort_order | INT | Order within the day |
| is_break | BOOL | Whether this is a non-instructional period |
| is_active | BOOL | Whether this period is active |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | |

**`rooms`** — Physical classrooms or venues.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools(id)` |
| name | TEXT | e.g. "Room 101", "Science Lab", "Library" |
| capacity | INT | Maximum student capacity |
| room_type | TEXT | e.g. "classroom", "lab", "library", "hall" |
| is_active | BOOL | |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | |

**`timetable_entries`** — The core scheduling entity: which teacher teaches which subject in
which class, in which period, on which day of week, in which room, during which academic term.

| Column | Type | Notes |
|--------|------|-------|
| id | UUID | Primary key |
| school_id | UUID | References `schools(id)` |
| academic_term_id | UUID | References `academic_terms(id)` |
| class_id | UUID | References `classes(id)` |
| subject_id | UUID | References `school_subjects(id)` |
| teacher_id | UUID | References `teachers(id)` |
| period_id | UUID | References `periods(id)` |
| room_id | UUID | References `rooms(id)` |
| day_of_week | INT | 1=Monday … 7=Sunday |
| is_active | BOOL | |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | |

### Constraints

- `UNIQUE (school_id, academic_term_id, class_id, period_id, day_of_week)` — A class cannot
  have two entries in the same period on the same day.
- `UNIQUE (school_id, academic_term_id, teacher_id, period_id, day_of_week)` — A teacher
  cannot be scheduled in two places at once.
- `UNIQUE (school_id, academic_term_id, room_id, period_id, day_of_week)` — A room cannot host
  two classes at once.
- Composite FK: `(timetable_entries.class_id, timetable_entries.school_id)` →
  `classes(id, school_id)` — ensures class belongs to same school.
- Composite FK: `(timetable_entries.subject_id, timetable_entries.school_id)` →
  `school_subjects(id, school_id)` — ensures subject belongs to same school.
- Composite FK: `(timetable_entries.teacher_id, timetable_entries.school_id)` →
  `teachers(id, school_id)` — ensures teacher belongs to same school.
- Composite FK: `(timetable_entries.period_id, timetable_entries.school_id)` →
  `periods(id, school_id)` — ensures period belongs to same school.
- Composite FK: `(timetable_entries.room_id, timetable_entries.school_id)` →
  `rooms(id, school_id)` — ensures room belongs to same school.

### Indexes

- `idx_timetable_entries_class_day` on `(class_id, day_of_week)` — student/teacher daily view.
- `idx_timetable_entries_teacher_day` on `(teacher_id, day_of_week)` — teacher weekly view.
- `idx_timetable_entries_term` on `(academic_term_id, school_id)` — term-level timetable export.

## Alternatives Considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| No timetable module | Simpler, ships faster | Schools cannot schedule classes; core SMS gap | Rejected — essential feature |
| Simple day/time strings on assessments | Minimal schema change | No room/teacher conflict detection; no weekly view | Rejected — insufficient |
| Full timetable engine (chosen) | Conflict detection, weekly views, room management | More schema, more UI complexity | Accepted — required for SMS |

## Consequences

### Positive

- Enables class schedules, teacher schedules, and room allocation.
- Conflict detection prevents double-booking teachers and rooms.
- Aligns Somotracker with competing SMS platforms.
- Multi-tenancy preserved via `school_id` composite FKs.

### Negative

- New UI complexity for timetable management (drag-and-drop or grid-based entry).
- Timetable must be rebuilt each term/academic year.
- Attendance recording needs to reference timetable entries to know which class meets when.

### Neutral / Risks

- Timetable entries are tied to academic terms; mid-term changes require careful handling.
- Teacher qualifications (`teacher_qualifications`) should ideally be validated against
  timetable subject assignments (deferred validation).

## Links

- Classes/streams: `docs/specs/043-classes-streams.md`
- Subjects: `docs/specs/045-subjects-curriculum.md`
- Teachers: `docs/specs/036-teacher-role.md`
- Academic terms: `docs/specs/044-academic-years-terms.md`
- Multi-tenancy: `docs/adr/0002-multi-tenancy-model.md`