# SPEC-030: Expire Pending School Invites

Endpoint: Background job (no HTTP endpoint)

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-030 |
| title | Expire Pending School Invites |
| status | draft |
| depends_on | specs/glossary.md, ADR-0019 (RBAC) |
| api_endpoint | N/A (background job) |
| owner | backend |

## Summary

A background job transitions pending school invites to `'expired'` status once their `expires_at` timestamp has passed. Currently, invites remain `'pending'` forever after expiry — `AcceptInvite` rejects them at accept time, but they are never cleaned up. This job ensures data hygiene and prevents stale pending invites from accumulating.

## Request

N/A — background job, no HTTP request.

## Response (success)

N/A — background job, no HTTP response.

## Response (errors)

N/A — errors are logged but do not fail the job.

## Business rules

1. An invite is expired when `expires_at < NOW()` AND `status = 'pending'`.
2. Expiry transitions status from `'pending'` to `'expired'` (terminal state).
3. Already-accepted, rescinded, or expired invites are not touched.
4. The job runs periodically (e.g., every 5 minutes).
5. Errors are logged but do not crash the job — the next run retries.

## Tests required

| Test type | What to verify |
|-----------|----------------|
| Unit | Service correctly identifies expired invites and transitions them |
| Unit | Non-expired pending invites are not touched |
| Unit | Already-accepted/rescinded invites are not touched |
| Integration | Background job marks expired invites in a real database |

## Acceptance criteria

Given pending invites with `expires_at` in the past
When the expiry job runs
Then those invites have `status = 'expired'`

Given pending invites with `expires_at` in the future
When the expiry job runs
Then those invites remain `status = 'pending'`

Given accepted/rescinded invites
When the expiry job runs
Then those invites keep their current status

## Open questions

- Run interval: how often should the job run? (Suggested: 5 minutes)
- Should expiry be part of the existing cleanup worker or a new worker?

## Links

- Review: `docs/reviews/invite-flow-review.md` (Gap 3)
- RBAC: `docs/adr/0019-rbac-authorization.md`
- Glossary: `specs/glossary.md`
