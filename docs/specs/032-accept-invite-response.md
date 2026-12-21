# SPEC-032: Accept Invite Response with School and Role

Endpoint: `POST /api/v1/school-invites/accept`

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-032 |
| title | Accept Invite Response with School and Role |
| status | approved |
| depends_on | specs/glossary.md, ADR-0019 (RBAC) |
| api_endpoint | POST /api/v1/school-invites/accept |
| owner | backend | frontend |

## Summary

The accept invite response currently returns only `{ok: true, message: "Invite accepted"}`. After accepting, the frontend needs to know which school the user joined and what role they have, so it can redirect to the correct school dashboard. This spec adds `school_id` and `role` to the accept response.

## Request

No change to the request body:

```
POST /api/v1/school-invites/accept
Cookie: session=<session_token>
Content-Type: application/json

{
  "token": "invite-token"
}
```

## Response (success)

```
HTTP 200 OK
Content-Type: application/json

{
  "ok": true,
  "message": "Invite accepted",
  "school_id": "019...",
  "role": "teacher"
}
```

| Field | Type | Notes |
|-------|------|-------|
| ok | boolean | Always true on success |
| message | string | Human-readable message |
| school_id | string | UUID of the school the user joined |
| role | string | Role assigned on the school (viewer, teacher, admin, owner) |

## Response (errors)

No change.

| Status | Code | Condition |
|--------|------|-----------|
| 400 | `invalid_request` | Missing or invalid token |
| 401 | `unauthenticated` | No or invalid session |
| 403 | `forbidden` | Email mismatch, school not active |
| 404 | `not_found` | Invite not found or already used |
| 409 | `conflict` | Invite already accepted, or user already a member |
| 429 | `rate_limited` | Too many requests |
| 500 | `internal_error` | Unexpected server error |

## Business rules

1. `school_id` is the school from the accepted invite.
2. `role` is the role from the accepted invite.
3. Both fields are always present on a successful accept.
4. No behavior change to the accept logic itself — only the response shape changes.

## Tests required

| Test type | What to verify |
|-----------|----------------|
| Unit | Service returns school_id and role on successful accept |
| Unit | Handler returns school_id and role in HTTP 200 response |
| Unit | All existing error paths still work unchanged |

## Acceptance criteria

Given a pending invite for school S with role R
When a user accepts the invite
Then the response includes `school_id: S.id` and `role: R`

## Open questions

- Should the response also include the organization_id? (Defer — frontend can get it from /me)

## Links

- Review: `docs/reviews/invite-flow-review.md` (Gap 8)
- RBAC: `docs/adr/0019-rbac-authorization.md`
- Glossary: `specs/glossary.md`
