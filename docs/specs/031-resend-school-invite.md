# SPEC-031: Resend School Invite

Endpoint: `POST /api/v1/school-invites/{id}/resend`

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-031 |
| title | Resend School Invite |
| status | draft |
| depends_on | specs/glossary.md, ADR-0019 (RBAC), SPEC-029 (list school invites) |
| api_endpoint | POST /api/v1/school-invites/{id}/resend |
| owner | backend | frontend |

## Summary

Resends a school invite by regenerating its token, resetting its expiry, and re-sending the invite email. This allows an inviter or school owner to re-send an invite that was never received, has expired, or was lost. Only pending or expired invites can be re-sent; accepted or rescinded invites cannot.

## Request

```
POST /api/v1/school-invites/{id}/resend
Cookie: session=<session_token>
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| id | string (path) | Yes | Invite UUID |

## Response (success)

```
HTTP 200 OK
Content-Type: application/json

{
  "ok": true,
  "message": "Invite resent",
  "invite": {
    "id": "019...",
    "email": "teacher@example.com",
    "role": "teacher",
    "status": "pending",
    "token": "new-token-...",
    "expires_at": "2026-01-21T00:00:00Z"
  }
}
```

| Field | Type | Notes |
|-------|------|-------|
| ok | boolean | Always true on success |
| message | string | Human-readable message |
| invite.id | string | Invite UUID |
| invite.email | string | Invitee email |
| invite.role | string | Invited role |
| invite.status | string | Always 'pending' after resend |
| invite.token | string | New invite token |
| invite.expires_at | string | New expiry timestamp (RFC3339) |

## Response (errors)

| Status | Code | Condition |
|--------|------|-----------|
| 400 | `invalid_request` | Invalid invite ID |
| 401 | `unauthenticated` | No or invalid session |
| 403 | `forbidden` | No active school membership, insufficient role, or not the inviter/owner |
| 404 | `not_found` | Invite not found |
| 409 | `conflict` | Invite is already accepted or rescinded (cannot resend) |
| 429 | `rate_limited` | Too many requests |
| 500 | `internal_error` | Unexpected server error |

## Business rules

1. Only the invite's creator (inviter) or a school Owner can resend an invite.
2. Only invites with status `'pending'` or `'expired'` can be re-sent.
3. Accepted or rescinded invites cannot be re-sent (returns 409 conflict).
4. Resending generates a new secure random token and resets `expires_at` to now + 7 days.
5. The invite status is set to `'pending'` after resend.
6. An invite email is sent to the invitee with the new magic accept link.
7. If email delivery fails, the error is logged but the resend still succeeds (invite exists in DB).
8. The invite must belong to the user's active school.

## Tests required

| Test type | What to verify |
|-----------|----------------|
| Unit | Service resends a pending invite (new token, new expiry, status pending) |
| Unit | Service resends an expired invite (status reset to pending) |
| Unit | Service rejects resend of accepted invite (409 conflict) |
| Unit | Service rejects resend of rescinded invite (409 conflict) |
| Unit | Handler returns 401 without session |
| Unit | Handler returns 403 for non-inviter non-owner |
| Unit | Handler returns 404 for non-existent invite |
| Unit | Email failure does not fail the resend |
| Integration | End-to-end POST returns new token and expiry |

## Acceptance criteria

Given a pending invite exists
When the inviter POSTs /api/v1/school-invites/{id}/resend
Then a new token is generated, expires_at is reset, status is 'pending', and email is sent

Given an expired invite exists
When the inviter POSTs /api/v1/school-invites/{id}/resend
Then status is reset to 'pending' with a new token and expiry

Given an accepted invite exists
When any user POSTs /api/v1/school-invites/{id}/resend
Then 409 conflict is returned

Given a non-inviter non-owner user POSTs to resend
Then 403 forbidden is returned

## Open questions

- Should there be a rate limit on resend attempts per invite? (Defer to future)
- Should resend work across different active schools? (No - must belong to active school)

## Links

- Review: `docs/reviews/invite-flow-review.md` (Gap 6)
- RBAC: `docs/adr/0019-rbac-authorization.md`
- Glossary: `specs/glossary.md`
- List invites spec: `specs/029-list-school-invites.md`
