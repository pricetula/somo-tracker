# SPEC-050: Dashboard

Endpoint: `GET /api/v1/dashboard`

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-050 |
| title | Dashboard |
| status | draft |
| depends_on | specs/glossary.md, specs/034-owner-role.md, specs/035-admin-role.md, specs/036-teacher-role.md, specs/037-viewer-role.md, specs/038-guardian-role.md, specs/041-students-management.md, specs/046-assessments-grading.md, specs/047-attendance-tracking.md |
| api_endpoint | `GET /api/v1/dashboard` |
| owner | fullstack |

## Summary

The dashboard is the landing page after authentication. It displays role-scoped summary widgets: quick stats (student count, teacher count, class count), recent attendance, upcoming assessments, and notifications. The content and metrics visible depend on the user's role and their active school. Owners and admins see school-wide metrics; teachers see metrics for their assigned classes; viewers see read-only school-wide data; guardians see data for their linked children (deferred).

## Widgets by role

### School-wide widgets (owner, admin, viewer)

| Widget | Data | Role |
|--------|------|------|
| Total students | Count of active students in school | owner, admin, viewer |
| Total teachers | Count of active teachers in school | owner, admin, viewer |
| Total classes | Count of active classes in school | owner, admin, viewer |
| Attendance today | Present/absent/late count for today | owner, admin, viewer |
| Recent assessments | Latest 5 assessments created | owner, admin, viewer |
| School info | Name, level, academic year | owner, admin, viewer |

### Teacher widgets (teacher)

| Widget | Data |
|--------|------|
| My classes | Classes the teacher is assigned to |
| My students | Students enrolled in the teacher's classes |
| Today's attendance | Attendance status for the teacher's classes today |
| Pending assessments | Assessments the teacher needs to enter results for |

### Guardian widgets (guardian — deferred)

| Widget | Data |
|--------|------|
| My children | Linked children summary |
| Children's attendance | Attendance for linked children (deferred) |
| Children's results | Assessment results for linked children (deferred) |

## Endpoints

### Get dashboard data: `GET /api/v1/dashboard`

**Authorization:** `rbac.RequireViewer` — all authenticated users with an active school.

**Response:** Role-scoped JSON with widget data. Each widget includes only data the user is authorized to see.

```json
{
  "ok": true,
  "school": {
    "id": "...",
    "name": "...",
    "academic_year": "2025",
    "term": "Term 1"
  },
  "widgets": {
    "stats": {
      "total_students": 450,
      "total_teachers": 28,
      "total_classes": 18
    },
    "attendance_today": {
      "present": 420,
      "absent": 25,
      "late": 5
    },
    "recent_assessments": [...]
  }
}
```

## Business rules

1. **Active school required.** The dashboard uses the session's `active_school_id`. Users with no active school see a school selection prompt.
2. **Role-scoped data.** Each widget returns only data the user's role permits. Teachers see only their classes' students; owners/admins see all.
3. **Cached data.** Dashboard data is computed from live tables (no separate dashboard table) but may be cached briefly for performance.
4. **Real-time status.** Attendance today reflects records recorded so far today; counts update as teachers record attendance.

## Tests required

| Test type | What to verify |
|-----------|----------------|
| Unit | Owner sees school-wide stats |
| Unit | Teacher sees only their classes' students |
| Unit | Viewer sees read-only school-wide data |
| Unit | Guardian sees only linked children's data (deferred) |
| Integration | GET `/api/v1/dashboard` returns 200 with role-scoped widgets |

## Acceptance criteria

Given an admin loads the dashboard:
- When the dashboard loads, then school-wide stats (students, teachers, classes) reflect all records in the active school.

Given a teacher loads the dashboard:
- When the dashboard loads, then only classes the teacher is assigned to are shown in "My classes".

Given a viewer loads the dashboard:
- When the dashboard loads, then all widgets are read-only and show school-wide aggregate data.

## Open questions

- Should the dashboard be server-rendered or client-side fetched?
- Are there role-specific dashboard layouts, or one layout with conditional widgets?

## Links

- Glossary: `specs/glossary.md`
- RBAC: `docs/adr/0019-rbac-authorization.md`
- Role specs: `specs/034-owner-role.md` through `specs/038-guardian-role.md`
- Students management: `specs/041-students-management.md`
- Assessments & grading: `specs/046-assessments-grading.md`
- Attendance tracking: `specs/047-attendance-tracking.md`
