# SPEC-038: Parent Role Specification

Endpoint: N/A (role definition)

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-038 |
| title | Parent Role Specification |
| status | draft |
| depends_on | specs/glossary.md, ADR-0019 (RBAC), ADR-0031 (role-based user API endpoints), ADR-0013 (guardian management) |
| api_endpoint | N/A |
| owner | product |

## Summary

The **Parent** role is a system user with login access. Parents provide guardian oversight of their linked student(s). Parents have read-only access within their own role, equivalent to Viewer level authorization.

## Capabilities

| Action | Allowed | Notes |
|--------|---------|-------|
| View parents | Yes | `/parents` page shows all parents in the school |
| View other roles | No | Cannot see admins, owners, teachers, or viewers |
| Create users | No | |
| Edit own name | Yes | Via profile (deferred to future release) |
| Edit user email | No | Read-only; changes require account recovery (ADR-0026) |
| Deactivate users | No | |
| View user detail | No | Only own profile |
| View linked students | No | Deferred — students have their own section |
| Login | Yes | Parents are system users with OTP-based login |

## Frontend Pages

| Page | Path | Purpose |
|------|------|---------|
| Parents list | `/parents` | Lists all parents in the school |
| Own profile | Deferred | View/edit own profile (future release) |

## Authorization

- **RBAC level**: 0 (equivalent to viewer)
- Can perform actions requiring `viewer` role only
- Cannot perform actions requiring `teacher`, `admin`, or `owner` roles

## Business Rules

1. Parents can view the list of all parents in their active school.
2. Parents cannot view users of other roles (admins, owners, teachers, viewers).
3. Parents cannot create, edit, or deactivate any users.
4. Parents can edit their own name via profile (deferred).
5. Parents cannot access user detail pages for other users.
6. Parents can log in via OTP authentication (system user, not contact-only).
7. Parent-student linkage is deferred — students have their own section (per product decision).

## Tests Required

| Test type | What to verify |
|-----------|----------------|
| Unit | Parent can view `/parents` list for their school |
| Unit | Parent cannot access `/teachers` list (403) |
| Unit | Parent cannot deactivate any user (403) |
| Integration | GET `/api/v1/parents` returns only parents for the active school |

## Open questions

- Can a parent view their own detail page, or only the list view?
- When student management is built, will parents see their linked children in the user list or a separate view?

## Links

- RBAC: `docs/adr/0019-rbac-authorization.md`
- API endpoints: `docs/adr/0031-role-based-user-api-endpoints.md`
- Guardian management: `docs/adr/0013-guardian-management.md`
- Glossary: `specs/glossary.md`
