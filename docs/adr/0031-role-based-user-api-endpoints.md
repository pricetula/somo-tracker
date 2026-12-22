# ADR-0031: Role-Based User Management API Endpoints

## Metadata

| Field | Value |
|-------|-------|
| id | ADR-0031 |
| title | Role-Based User Management API Endpoints |
| status | proposed |
| date | 2026-12-21 |
| author | backend |
| deciders | backend, frontend, product |
| relates_to | ADR-0019 (RBAC), ADR-0027 (data table component) |

## Status

proposed

## Context

The users listing feature (PR #368, #369, #370) initially used a single endpoint `GET /api/v1/auth/users` with query parameters for role filtering (`?role=teacher`). The frontend had a general `/users` listing page plus role-specific pages (`/teachers`, `/admins`, `/owners`, `/viewers`) that all called the same endpoint with different `role` filter values.

This design has several drawbacks:

1. **Route ambiguity**: `GET /api/v1/auth/users` mixes authentication concerns (OTP, sessions, recovery) with user management concerns (listing, detail, deactivation).
2. **Role-specific frontend pages call the same backend endpoint** with different query params, making it harder to apply role-specific authorization middleware per endpoint.
3. **Future endpoints** (user detail, deactivation, reactivation) would need to live under `/auth/users/:id` which conflates auth session management with user resource management.
4. **School management systems** typically expose role-scoped user lists (teachers, admins, owners, parents) as distinct resources, not as filtered views of a generic "users" collection.

## Decision

Adopt **role-based user management API endpoints** under `/api/v1/`:

| Role | Endpoint | Frontend Page |
|------|----------|---------------|
| Teachers | `GET /api/v1/teachers` | `/teachers` |
| Admins | `GET /api/v1/admins` | `/admins` |
| Owners | `GET /api/v1/owners` | `/owners` |
| Viewers | `GET /api/v1/viewers` | `/viewers` |
| Parents | `GET /api/v1/parents` | `/parents` |

Each endpoint:
- Returns users with that specific role for the active school
- Supports cursor-based pagination, search (email/name), and status filter
- Requires an active school membership
- Authorization: viewer+ can list; admin+ can manage (detail, deactivate, reactivate)

User detail and management endpoints live under the same role-based prefix:
- `GET /api/v1/{role}/:id` — user detail
- `PATCH /api/v1/{role}/:id` — update name only (email read-only)
- `POST /api/v1/{role}/:id/deactivate` — soft delete + revoke sessions
- `POST /api/v1/{role}/:id/reactivate` — restore

The general `/auth/users` endpoint is **not created** — all user management goes through role-specific routes.

## Alternatives Considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| Single `GET /api/v1/auth/users?role=X` | One endpoint, simple | Conflates auth with user mgmt; harder to apply per-role auth middleware; doesn't match frontend route structure | Rejected |
| Role-based routes under `/api/v1/users/{role}` | Groups under "users" | Deeper nesting (>2 levels), violates API route design guidelines | Rejected |
| Role-based routes at top level `/api/v1/{role}` (chosen) | Flat, matches frontend pages, clear authorization boundaries, follows route design guidelines (< 2 levels nesting) | More endpoints to document | Accepted |

## Consequences

### Positive

- Frontend routes map 1:1 to backend routes (`/teachers` ↔ `GET /api/v1/teachers`)
- Role-specific authorization middleware can be applied per endpoint
- Clear separation between auth (OTP, sessions) and user management
- Easy to add role-specific fields or behavior in the future

### Negative

- More endpoints to maintain (5 list endpoints + detail/deactivate/reactivate per role)
- Some code duplication across role endpoints (can be mitigated with shared handlers/middleware)

### Neutral / Risks

- Parent role (`/parents`) may need guardian-student linkage fields in the future (deferred per ADR-0013)
- If a user has multiple roles across schools, they may appear in multiple role lists

## Links

- RBAC: `docs/adr/0019-rbac-authorization.md`
- Data table: `docs/adr/0027-data-table-component.md`
- Guardian management: `docs/adr/0013-guardian-management.md`
