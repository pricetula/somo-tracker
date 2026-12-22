# SPEC-036: Teacher Role Specification

Endpoint: N/A (role definition)

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-036 |
| title | Teacher Role Specification |
| status | draft |
| depends_on | specs/glossary.md, ADR-0019 (RBAC), ADR-0031 (role-based user API endpoints) |
| api_endpoint | N/A |
| owner | product |

## Summary

The **Teacher** role handles instruction and assessment: create assessments, enter results, mark attendance for assigned streams. Teachers have limited user management visibility — own role only.

## Capabilities

| Action | Allowed | Notes |
|--------|---------|-------|
| View teachers | Yes | `/teachers` page shows all teachers in the school |
| View other roles | No | Cannot see admins, owners, viewers, or guardians |
| Create users | No | |
| Edit own name | Yes | Via profile (deferred to future release) |
| Edit user email | No | Read-only |
| Deactivate users | No | |
| View user detail | No | Only own profile |

## Frontend Pages

| Page | Path | Purpose |
|------|------|---------|
| Teachers list | `/teachers` | Lists all teachers in the school |
| Own profile | Deferred | View/edit own profile (future release) |

## Authorization

- **RBAC level**: 1
- Can perform actions requiring `teacher` role only
- Cannot perform actions requiring `admin` or `owner` roles

## Business Rules

1. Teachers can view the list of all teachers in their active school.
2. Teachers cannot view users of other roles (admins, owners, viewers, guardians).
3. Teachers cannot create, edit, or deactivate any users.
4. Teachers can edit their own name via profile (deferred).
5. Teachers cannot access user detail pages for other users.

## Tests Required

| Test type | What to verify |
|-----------|----------------|
| Unit | Teacher can view `/teachers` list for their school |
| Unit | Teacher cannot access `/admins` list (403) |
| Unit | Teacher cannot deactivate any user (403) |
| Integration | GET `/api/v1/teachers` returns only teachers for the active school |

## Open questions

- Can a teacher view their own detail page, or only the list view?
- Are teachers restricted to specific streams/classes for assessment purposes?

## Links

- RBAC: `docs/adr/0019-rbac-authorization.md`
- API endpoints: `docs/adr/0031-role-based-user-api-endpoints.md`
- Teacher qualification: `docs/adr/0014-teacher-qualification-subject-assignment.md`
- Glossary: `specs/glossary.md`
