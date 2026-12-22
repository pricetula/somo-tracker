# SPEC-053: Timetable & Scheduling API

Endpoint: `METHOD /api/v1/timetable/...`

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-053 |
| title | Timetable & Scheduling API |
| status | draft |
| depends_on | specs/glossary.md, specs/043-classes-streams.md, specs/045-subjects-curriculum.md, specs/044-academic-years-terms.md, ADR-0033 |
| api_endpoint | Various `/api/v1/timetable/*` |
| owner | backend | frontend |

## Summary

Defines the API for managing school timetables: periods, rooms, and timetable entries that
assign teachers, subjects, classes, periods, and rooms to specific days of the week during an
academic term.

## Periods

### List Periods
```
GET /api/v1/timetable/periods
```

| Query Param | Type | Required | Notes |
|-------------|------|----------|-------|
| school_id | uuid | Yes | Scope to a school |
| is_active | boolean | No | Filter by active status |

### Create Period
```
POST /api/v1/timetable/periods
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| school_id | uuid | Yes | |
| name | string | Yes | e.g. "Period 1" |
| start_time | time | Yes | HH:MM |
| end_time | time | Yes | HH:MM |
| sort_order | integer | No | Default 0 |
| is_break | boolean | No | Default false |

## Rooms

### List Rooms
```
GET /api/v1/timetable/rooms
```

| Query Param | Type | Required | Notes |
|-------------|------|----------|-------|
| school_id | uuid | Yes | |
| is_active | boolean | No | |

### Create Room
```
POST /api/v1/timetable/rooms
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| school_id | uuid | Yes | |
| name | string | Yes | e.g. "Room 101" |
| capacity | integer | No | |
| room_type | string | No | e.g. "classroom", "lab" |

## Timetable Entries

### List Timetable Entries
```
GET /api/v1/timetable/entries
```

| Query Param | Type | Required | Notes |
|-------------|------|----------|-------|
| school_id | uuid | Yes | |
| academic_term_id | uuid | No | |
| class_id | uuid | No | Filter by class |
| teacher_id | uuid | No | Filter by teacher |
| day_of_week | integer | No | 1=Monday … 7=Sunday |

### Create Timetable Entry
```
POST /api/v1/timetable/entries
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| school_id | uuid | Yes | |
| academic_term_id | uuid | Yes | |
| class_id | uuid | Yes | |
| subject_id | uuid | Yes | References school_subjects |
| teacher_id | uuid | Yes | |
| period_id | uuid | Yes | |
| room_id | uuid | Yes | |
| day_of_week | integer | Yes | 1-7 |

### Update Timetable Entry
```
PUT /api/v1/timetable/entries/{id}
```

### Delete Timetable Entry
```
DELETE /api/v1/timetable/entries/{id}
```

### Class Weekly View
```
GET /api/v1/timetable/classes/{classId}/weekly
```
Returns all timetable entries for a class organized by day_of_week and period.

### Teacher Weekly View
```
GET /api/v1/timetable/teachers/{teacherId}/weekly
```
Returns all timetable entries for a teacher organized by day_of_week and period.

## Business Rules

1. A class cannot have two timetable entries in the same period on the same day
   (enforced by unique constraint).
2. A teacher cannot be scheduled in two places at once (enforced by unique constraint).
3. A room cannot host two classes at once (enforced by unique constraint).
4. All entities (class, subject, teacher, period, room) must belong to the same school
   (enforced by composite foreign keys).
5. Timetable entries are scoped to an academic term; entries must be recreated each term.

## Tests Required

| Test type | What to verify |
|-----------|----------------|
| Unit | Unique constraint prevents double-booking |
| Unit | Composite FK prevents cross-school assignment |
| Integration | Class weekly view returns entries grouped by day |
| Integration | Teacher weekly view returns entries grouped by day |
| Contract | 400 on invalid day_of_week (outside 1-7) |
| Contract | 403 if user lacks access to the school |

## Acceptance Criteria

Given a school administrator creates periods and rooms
When they create timetable entries for a class
Then the entries are stored with proper school scoping
And no double-booking of teachers or rooms is possible
And the class weekly view displays entries organized by day and period

## Open Questions

- Should timetable entries support date-specific overrides (e.g., a special schedule for one day)?
- Should there be a timetable copy/clone feature to duplicate from previous term?
- Should periods support multiple days (e.g., "Monday, Wednesday, Friday")?

## Links

- Architecture: `docs/adr/0033-timetable-scheduling-module.md`
- Classes: `docs/specs/043-classes-streams.md`
- Subjects: `docs/specs/045-subjects-curriculum.md`
- Academic terms: `docs/specs/044-academic-years-terms.md`