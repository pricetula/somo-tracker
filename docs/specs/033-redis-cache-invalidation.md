# SPEC-033: User-Scoped Redis Session Cache Invalidation

## Metadata

| Field | Value |
|-------|-------|
| id | SPEC-033 |
| title | User-Scoped Redis Session Cache Invalidation |
| status | approved |
| depends_on | specs/glossary.md |
| api_endpoint | N/A (internal optimization) |
| owner | backend |

## Summary

The `invalidateUserSessionCache` function in `SessionResolver` currently scans ALL `session:*` keys in Redis (O(N) scan) to find and delete keys belonging to a specific user. This is slow at scale. The fix adds a reverse index `user:sessions:<userID>` (Redis SET) that maps each user ID to their set of session token hashes. Invalidation then only deletes the relevant keys (O(M) where M = user's session count).

## Current Behavior

1. `setCachedSession` stores session at `session:<tokenHash>` with TTL
2. `invalidateUserSessionCache` scans `session:*` keys (SCAN), parses each value, checks user_id, deletes matching keys — O(N) where N = total cached sessions
3. `RevokeSession` deletes a single `session:<tokenHash>` key — O(1)

## Target Behavior

1. `setCachedSession` additionally adds `tokenHash` to Redis SET `user:sessions:<userID>` with matching TTL
2. `invalidateUserSessionCache` retrieves all keys from `user:sessions:<userID>`, deletes each `session:<tokenHash>`, then deletes the index key — O(M) where M = user's session count
3. `RevokeSession` additionally removes `tokenHash` from `user:sessions:<userID>` set — O(1)

## Business rules

1. Session-to-user index key: `user:sessions:<userID>` (Redis SET of tokenHash strings)
2. Index key TTL matches session TTL (SessionCacheTTL = 5 minutes)
3. If Redis is unavailable, degradation is graceful (best-effort, logged)
4. Index entries are cleaned up when sessions expire (TTL-based) or are explicitly invalidated
5. No behavior change to API consumers — only internal performance improvement

## Tests required

| Test type | What to verify |
|-----------|----------------|
| Unit | `setCachedSession` adds tokenHash to `user:sessions:<userID>` set |
| Unit | `invalidateUserSessionCache` uses the index set instead of scanning all keys |
| Unit | `RevokeSession` removes tokenHash from `user:sessions:<userID>` set |
| Unit | Graceful degradation when Redis is nil |
| Integration | End-to-end: cache session, invalidate by user, verify only user's sessions deleted |

## Acceptance criteria

Given a user with 3 cached sessions
When `invalidateUserSessionCache` is called for that user
Then only those 3 session keys are deleted (not all session keys)

Given 1000 cached sessions across 100 users
When invalidating 1 user's 5 sessions
Then SCAN is not used; only 5 specific keys + 1 index key are touched

## Open questions

- Should the index use Redis SET or SORTED SET? (SET is sufficient — we just need membership)
- Should index keys have independent TTL or match session TTL? (Match session TTL for simplicity)

## Links

- Review: `docs/reviews/invite-flow-review.md` (Gap 9)
- Session resolver: `backend/internal/platform/middleware/session_resolver.go`
