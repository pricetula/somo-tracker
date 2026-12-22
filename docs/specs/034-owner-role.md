# SPEC-034: Owner Role Specification

Endpoint: N/A (role definition)

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-034 |
| title | Owner Role Specification |
| status | draft |
| depends_on | specs/glossary.md, ADR-0019 (RBAC), ADR-0031 (role-based user API endpoints) |
| api_endpoint | N/A |
| owner | product |

## Summary

The **Owner** role has full control over the school. Owners are created during onboarding. There can be multiple owners per school.

## Capabilities

| Action | Allowed | Notes |
|--------|---------|-------|
| View all users (all roles) | Yes | Access to `/teachers`, `/admins`, `/owners`, `/viewers`, `/guardians` |
| Create users (any role) | Yes | Via invitation flow (`/invites`) |
| Edit any user's name | Yes | Via `PATCH /api/v1/{role}/:id` |
| Edit user email | No | Read-only; changes require account recovery (ADR-0026) |
| Deactivate users | Yes | Any user in the school including other owners; revokes all sessions |
| Reactivate users | Yes | Any deactivated user in the school |
| View user detail | Yes | Any user in the school |
| Transfer school ownership | No | Deferred to future release |
| Deactivate self | No | A user cannot deactivate themselves |

## Frontend Pages

| Page | Path | Purpose |
|------|------|---------|
| Owners list | `/owners` | Lists all owners in the school |
| User detail | General route | View/edit any user's details |

## Authorization

- **RBAC level**: 3 (highest)
- Can perform actions requiring `admin`, `teacher`, or `viewer` roles
- Can deactivate any user in the same active school, including other owners
- Cannot deactivate self (403)

## Business Rules

1. Owners are created during school onboarding.
2. Multiple owners can exist per school.
3. An owner can deactivate any user in the same school, including other owners.
4. An owner cannot deactivate themselves (self-deactivation is blocked).
5. An owner can edit any user's name but not email.
6. Deactivating a user sets `deleted_at` and revokes all sessions.
7. Deactivated owners are excluded from all list queries.

## Tests Required

| Test type | What to verify |
|-----------|----------------|
| Unit | Owner can deactivate a teacher in the same school |
| Unit | Owner can deactivate another owner in the same school |
| Unit | Owner cannot deactivate themselves (403) |
| Unit | Owner can edit any user's name but not email |
| Integration | GET `/api/v1/owners` returns all owners for the active school |
| Integration | Owner accessing `/admins` list can see admin users |

## Open questions

- Is there a maximum number of owners per school?
- Can an owner transfer ownership to another user (deferred)?

## Links

- RBAC: `docs/adr/0019-rbac-authorization.md`
- API endpoints: `docs/adr/0031-role-based-user-api-endpoints.md`
- Account recovery: `docs/adr/0026-account-recovery.md`
- Glossary: `specs/glossary.md`
