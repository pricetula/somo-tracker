# SPEC-029: List School Invites

Endpoint: `GET /api/v1/school-invites`

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-029 |
| title | List School Invites |
| status | approved |
| depends_on | specs/glossary.md, ADR-0027 (data table component), ADR-0019 (RBAC) |
| api_endpoint | GET /api/v1/school-invites |
| owner | backend | frontend |

## Summary

List pending (and optionally other status) school invites for the active school with cursor-based pagination, search by email, and status filtering. This supports the DataTable UI component for viewing and managing invites.

## Request

```
GET /api/v1/school-invites
Cookie: session=<session_token>

Query parameters:
  limit     - Page size (default 50, max 1000)
  cursor    - Opaque pagination cursor (created_at + id)
  search    - Search by invitee email (partial match)
  status    - Filter by invite status (pending, accepted, rescinded, expired)
  sort      - Sort field (created_at only)
  order     - asc or desc (default desc)
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| limit | integer | No | Page size, default 50, max 1000 |
| cursor | string | No | Opaque pagination cursor |
| search | string | No | Partial email match |
| status | string | No | Filter by status |
| sort | string | No | Sort field, default `created_at` |
| order | string | No | `asc` or `desc`, default `desc` |

## Response (success)

```
HTTP 200 OK
Content-Type: application/json

{
  "data": [
    {
      "id": "019...",
      "email": "teacher@example.com",
      "role": "teacher",
      "status": "pending",
      "invited_by": "019...",
      "invited_by_email": "owner@example.com",
      "expires_at": "2026-01-14T00:00:00Z",
      "accepted_at": null,
      "created_at": "2026-01-07T00:00:00Z"
    }
  ],
  "meta": {
    "next_cursor": "opaque-cursor",
    "has_more": true
  }
}
```

| Field | Type | Notes |
|-------|------|-------|
| data[] | array | Invite records for the current page |
| meta.next_cursor | string\|null | Opaque cursor for next page, null when no more |
| meta.has_more | boolean | Whether another page exists |

## Response (errors)

| Status | Code | Condition |
|--------|------|-----------|
| 400 | `invalid_request` | Invalid limit, cursor, status, sort, or order |
| 401 | `unauthenticated` | No or invalid session |
| 403 | `forbidden` | No active school membership or insufficient role |
| 429 | `rate_limited` | Too many requests |
| 500 | `internal_error` | Unexpected server error |

## Business rules

1. Only invites for the user's active school are returned.
2. The user must have an active membership on the active school.
3. Cursor-based pagination uses `created_at` + `id` as the composite cursor.
4. Default sort is `created_at desc` (newest first).
5. Default limit is 50, max 1000.
6. Search matches on the invitee email (case-insensitive partial match).
7. Status filter accepts: `pending`, `accepted`, `rescinded`, `expired`.

## Tests required

| Test type | What to verify |
|-----------|----------------|
| Unit | Service returns correct page with cursor, search, status filter |
| Unit | Handler returns 401 without session, 400 on invalid params |
| Unit | Cursor pagination returns deterministic ordering |
| Integration | End-to-end GET returns correct data via HTTP |

## Acceptance criteria

Given a user with an active school membership
When they GET /api/v1/school-invites?limit=10
Then they receive up to 10 invites for their active school with `meta.has_more` and `meta.next_cursor`

Given multiple invites exist
When they paginate using `next_cursor`
Then they receive the next batch without duplicates or gaps

Given a search query
When they GET /api/v1/school-invites?search=teacher
Then only invites with matching email are returned

Given a status filter
When they GET /api/v1/school-invites?status=pending
Then only invites with that status are returned

Given no session
When they GET /api/v1/school-invites
Then they receive 401

## Open questions

- Should the list include the inviter's email (requires join with users table)?
- Should the list respect RBAC (e.g., viewer can see but not manage)?

## Links

- Architecture: `docs/adr/0027-data-table-component.md`
- RBAC: `docs/adr/0019-rbac-authorization.md`
- Glossary: `specs/glossary.md`
- Review: `docs/reviews/invite-flow-review.md` (Gap 4)
