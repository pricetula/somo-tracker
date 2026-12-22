# SPEC-037: Viewer Role Specification

Endpoint: N/A (role definition)

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-037 |
| title | Viewer Role Specification |
| status | draft |
| depends_on | specs/glossary.md, ADR-0019 (RBAC), ADR-0031 (role-based user API endpoints) |
| api_endpoint | N/A |
| owner | product |

## Summary

The **Viewer** role has read-only access to school data. Viewers have the lowest authorization level and limited user management visibility — own role only.

## Capabilities

| Action | Allowed | Notes |
|--------|---------|-------|
| View viewers | Yes | `/viewers` page shows all viewers in the school |
| View other roles | No | Cannot see admins, owners, teachers, or guardians |
| Create users | No | |
| Edit own name | Yes | Via profile (deferred to future release) |
| Edit user email | No | Read-only |
| Deactivate users | No | |
| View user detail | No | Only own profile |

## Frontend Pages

| Page | Path | Purpose |
|------|------|---------|
| Viewers list | `/viewers` | Lists all viewers in the school |
| Own profile | Deferred | View/edit own profile (future release) |

## Authorization

- **RBAC level**: 0 (lowest)
- Can perform actions requiring `viewer` role only
- Cannot perform actions requiring `teacher`, `admin`, or `owner` roles

## Business Rules

1. Viewers can view the list of all viewers in their active school.
2. Viewers cannot view users of other roles (admins, owners, teachers, guardians).
3. Viewers cannot create, edit, or deactivate any users.
4. Viewers can edit their own name via profile (deferred).
5. Viewers cannot access user detail pages for other users.

## Tests Required

| Test type | What to verify |
|-----------|----------------|
| Unit | Viewer can view `/viewers` list for their school |
| Unit | Viewer cannot access `/teachers` list (403) |
| Unit | Viewer cannot deactivate any user (403) |
| Integration | GET `/api/v1/viewers` returns only viewers for the active school |

## Open questions

- Can a viewer view their own detail page, or only the list view?

## Links

- RBAC: `docs/adr/0019-rbac-authorization.md`
- API endpoints: `docs/adr/0031-role-based-user-api-endpoints.md`
- Glossary: `specs/glossary.md`
