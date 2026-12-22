# SPEC-035: Admin Role Specification

Endpoint: N/A (role definition)

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-035 |
| title | Admin Role Specification |
| status | draft |
| depends_on | specs/glossary.md, ADR-0019 (RBAC), ADR-0031 (role-based user API endpoints) |
| api_endpoint | N/A |
| owner | product |

## Summary

The **Admin** role handles school management: users, subjects, grading, terms. Admins cannot transfer ownership.

## Capabilities

| Action | Allowed | Notes |
|--------|---------|-------|
| View all users (all roles) | Yes | Access to `/teachers`, `/admins`, `/owners`, `/viewers`, `/guardians` |
| Create users (any role) | Yes | Via invitation flow (`/invites`) |
| Edit any user's name | Yes | Via `PATCH /api/v1/{role}/:id` |
| Edit user email | No | Read-only; changes require account recovery (ADR-0026) |
| Deactivate users | Yes | Teachers, viewers, guardians, other admins, and owners; revokes all sessions |
| Reactivate users | Yes | Restores access to deactivated users |
| View user detail | Yes | Any user in the school |
| Transfer school ownership | No | Cannot transfer ownership (owner-only) |
| Deactivate self | No | A user cannot deactivate themselves |

## Frontend Pages

| Page | Path | Purpose |
|------|------|---------|
| Admins list | `/admins` | Lists all admins in the school |
| Teachers list | `/teachers` | Read access to teacher list |
| Owners list | `/owners` | Read access to owner list |
| Viewers list | `/viewers` | Read access to viewer list |
| Guardians list | `/guardians` | Read access to guardian list |
| User detail | General route | View/edit any user's details |

## Authorization

- **RBAC level**: 2
- Can perform actions requiring `admin`, `teacher`, or `viewer` roles
- Can deactivate any user in the same active school, including owners and other admins
- Cannot deactivate self (403)

## Business Rules

1. Admins can create users of any role via the invitation flow.
2. Admins can edit any user's name but not email.
3. Admins can deactivate teachers, viewers, guardians, other admins, and owners.
4. An admin cannot deactivate themselves (self-deactivation is blocked).
5. Deactivating a user sets `deleted_at` and revokes all sessions.
6. Deactivated users are excluded from all list queries.

## Tests Required

| Test type | What to verify |
|-----------|----------------|
| Unit | Admin can deactivate a teacher in the same school |
| Unit | Admin can deactivate an owner in the same school |
| Unit | Admin can deactivate another admin in the same school |
| Unit | Admin cannot deactivate themselves (403) |
| Unit | Admin can edit any user's name but not email |
| Integration | GET `/api/v1/admins` returns all admins for the active school |
| Integration | Admin accessing `/teachers` list can see teacher users |

## Open questions

- Can an admin promote a teacher to admin (via invitation role selection)?
- Can an admin demote themselves (deferred — self-management restrictions)?

## Links

- RBAC: `docs/adr/0019-rbac-authorization.md`
- API endpoints: `docs/adr/0031-role-based-user-api-endpoints.md`
- Account recovery: `docs/adr/0026-account-recovery.md`
- Glossary: `specs/glossary.md`
