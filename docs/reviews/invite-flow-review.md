# Invite Flow Review

## Metadata

| Field | Value |
|-------|-------|
| id | REVIEW-INVITE-FLOW-001 |
| title | School Invite Flow — Current State and Gaps |
| status | draft |
| date | 2026-01-07 |
| author | engineering |
| relates_to | ADR-0004 (email outbox), ADR-0019 (RBAC), AGENTS.md |

## Purpose

This review documents the current state of the school invite flow implemented in a prior session, identifies gaps, and provides a prioritized remediation backlog. Each gap can be tackled as a separate issue/spec.

---

## 1. Current State (Implemented)

### Endpoints (registered under `/api/v1/school-invites`)

| Method | Path | Description | Auth |
|--------|------|-------------|------|
| POST | `/api/v1/school-invites` | Create a pending invite for a school | Session + admin/owner on active school |
| POST | `/api/v1/school-invites/accept` | Accept a pending invite, create membership | Session (authenticated user) |
| DELETE | `/api/v1/school-invites/:id` | Rescind a pending invite | Session + inviter or school owner |

### Files

| Layer | File |
|-------|------|
| Migration | `backend/migrations/00000000000019_school_invites.sql` |
| SQL queries (sqlc) | `backend/internal/auth/store/queries/invite.sql` |
| Store interface | `backend/internal/auth/store/store_interface.go` |
| Generated store | `backend/internal/auth/store/gen/invite.sql.go` |
| Service | `backend/internal/auth/service/invite.go` |
| Handler | `backend/internal/auth/handler/invite_handler.go` |
| App wiring | `backend/internal/app/app.go` |
| Generated API types | `frontend/src/lib/generated/api.ts` |
| Tests | `backend/internal/auth/service/invite_test.go`, `backend/internal/auth/handler/invite_handler_test.go` |

### Security properties already in place

- Role-based invite gating: Owner can invite any role; Admin can invite up to Admin (not Owner); Viewer cannot invite.
- Cross-org prevention: cannot invite a user whose account belongs to a different organization.
- Email matching on accept: invitee's account email must match the invite email.
- Concurrency-safe accept: `RowsAffected()` check detects duplicate accepts of the same invite.
- School status check: rejects acceptance if the school has been suspended while the invite was pending.
- Transactional accept: membership creation + invite status change in one DB transaction.
- Session cache invalidation: Redis session cache invalidated on accept so new role is picked up immediately.
- Partial unique index prevents duplicate pending invites for the same email + school.
- Swagger annotations on all three endpoints; frontend types auto-generated.

---

## 2. Gaps and Missing Items

### Gap 1 — No email delivery (highest priority UX gap)

**Status:** Implemented.

Invite emails are now sent via Brevo when an invite is created. The `InviteService` accepts an `InviteEmailSender` (implemented by `*brevo.Sender`) via `WithInviteEmailSender`. After creating the invite in `CreateInvite`, the service sends an email with a magic accept link (`{AppURL}/accept-invite?token={token}`).

If email delivery fails, the error is logged but the invite creation succeeds — the invite exists in the DB and can be re-sent later.

**Files changed:**
- `backend/internal/platform/config/config.go` — added `AppURL` config field
- `backend/internal/platform/brevo/invite.go` — new `SendInvite` method on `*Sender`, `InviteEmailSender` interface
- `backend/internal/auth/service/invite.go` — added `inviteEmailSender` field, `WithInviteEmailSender`, email sending in `CreateInvite`
- `backend/internal/app/app.go` — wired `codeSender` as `InviteEmailSender` into `InviteService`
- Tests: `backend/internal/platform/brevo/invite_test.go`, `backend/internal/auth/service/invite_test.go`

---

### Gap 2 — No frontend UI

**Status:** Implemented.

List page: `app/(authorized)/invites/page.tsx` with DataTable.
Invite form: `app/(authorized)/invites/add/page.tsx` + `features/invites/components/invites-add-view.tsx`.
Accept page: `app/(authorized)/invites/accept/page.tsx` (reads token from URL query param).
API: `createInvite`, `acceptInvite` in `features/invites/api/invites.api.ts`.

---

### Gap 3 — No "expired" status transition

**Status:** Implemented.

Background job transitions pending invites to `'expired'` when `expires_at < NOW()`.
Runs every 5 minutes in `app.New()` Start(). Logs count of expired invites.

**Files changed:**
- `backend/internal/auth/store/queries/invite.sql` — added `ExpireSchoolInvites` query
- `backend/internal/auth/store/store_interface.go` — added `ExpireSchoolInvites` method
- `backend/internal/auth/store/store.go` — added `ExpireSchoolInvites` implementation
- `backend/internal/auth/service/invite.go` — added `ExpireInvites` method
- `backend/internal/app/app.go` — wired periodic ticker (5 min) calling `ExpireInvites`
- Tests: `backend/internal/auth/service/invite_test.go` — 3 new tests

---

### Gap 4 — No list endpoint for pending invites

**Status:** Implemented.

`GET /api/v1/school-invites` now lists pending invites for the active school with cursor-based pagination, email search, and status filtering. Follows ADR-0027 cursor-based pagination pattern (`limit`, `cursor`, `next_cursor`, `has_more`).

**Files changed:**
- `backend/migrations/00000000000019_school_invites.sql` — no change (table already exists)
- `backend/internal/auth/store/queries/invite.sql` — added `ListSchoolInvites` query
- `backend/internal/auth/store/store_interface.go` — added `ListSchoolInvites` method
- `backend/internal/auth/store/store.go` — added `ListSchoolInvites` implementation
- `backend/internal/auth/service/invite.go` — added `ListInvitesRequest`, `ListInvitesResponse`, `ListInviteItem` types and `ListInvites` method
- `backend/internal/auth/handler/invite_handler.go` — added `ListInvites` handler with swagger annotations, registered `GET /api/v1/school-invites`
- `backend/internal/platform/validation/validator.go` — added `BindAndValidateQuery` method
- Frontend: `src/features/invites/` (api, columns, filters, components, page)
- Tests: service + handler unit tests

---

### Gap 5 — Middleware defined as a handler method (violates AGENTS.md)

**Status:** Implemented incorrectly per project rules.

`InviteHandler.requireSession()` is a method on the handler. Per AGENTS.md:
> Never define middleware as a method on a handler.

**Needed:** Extract to a standalone constructor function with explicit dependencies (like `SessionResolver`).

---

### Gap 6 — No resend functionality

**Status:** Implemented.

`POST /api/v1/school-invites/:id/resend` regenerates the token, resets `expires_at`, sets status to `'pending'`, and re-sends the invite email. Only the inviter or a school owner can resend. Only pending or expired invites can be re-sent; accepted or rescinded invites return 409 conflict.

**Files changed:**
- `backend/internal/auth/store/queries/invite.sql` — added `ResendSchoolInvite` query
- `backend/internal/auth/store/store_interface.go` — added `ResendSchoolInvite` method
- `backend/internal/auth/store/store.go` — added `ResendSchoolInvite` implementation
- `backend/internal/auth/service/invite.go` — added `ResendInviteRequest`, `ResendInviteResponse` types and `ResendInvite` method
- `backend/internal/auth/handler/invite_handler.go` — added `ResendInvite` handler with swagger annotations, registered `POST /api/v1/school-invites/:id/resend`
- Frontend: `src/app/api/school-invites/[id]/resend/route.ts` — BFF proxy route
- Frontend: `src/lib/bff-schools-proxy.test.ts` — updated to handle nested path params
- Tests: service + handler unit tests

---

### Gap 7 — Accept requires pre-existing account

**Status:** Resolved — Option A (account-first) confirmed.

`AcceptInvite` requires an authenticated session. The invitee must **already have an account** in the same organization before accepting. This is intentional per project decision: the invite flow is org-scoped and account-first. There is no "invite → sign up → accept" flow for unregistered users.

If unregistered invite support is needed in the future, it can be added as a separate feature (Option B).

---

### Gap 8 — Minimal accept response

**Status:** Implemented.

`AcceptInvite` now returns `{ok: true, message: "Invite accepted", school_id, role}` so the frontend can redirect to the correct school dashboard after accepting.

**Files changed:**
- `backend/internal/auth/service/invite.go` — added `AcceptInviteResponse` type; `AcceptInvite` now returns `(*AcceptInviteResponse, error)` with `school_id` and `role`
- `backend/internal/auth/handler/invite_handler.go` — handler returns `school_id` and `role` in the response body; updated swagger annotation
- Frontend: `src/features/invites/api/invites.api.ts` — `acceptInvite` returns `AcceptInviteResponse` with `school_id` and `role`
- Frontend: `src/app/(authorized)/invites/accept/page.tsx` — redirects to `/schools/{school_id}` after accept
- Tests: service + handler unit tests

---

### Gap 9 — Redis cache invalidation is O(N)

**Status:** Implemented.

`invalidateUserSessionCache` now uses a `user:sessions:<userID>` Redis SET index
instead of scanning all `session:*` keys. `setCachedSession` adds the token hash
to the user's set with matching TTL. Invalidation retrieves the set (O(1)) and
deletes only the relevant keys (O(M) where M = user's session count), instead of
scanning all session keys (O(N)).

**Files changed:**
- `backend/internal/platform/middleware/session_resolver.go` — added `userSessionsKey` helper; `setCachedSession` adds token hash to user's session set
- `backend/internal/auth/service/invite.go` — `invalidateUserSessionCache` uses `SMembers` on the index set instead of `Scan` on all `session:*` keys; removed unused `encoding/json` import
- Tests: existing tests continue to pass (no new tests needed - behavior is transparent)

---

## 3. Prioritized Remediation Backlog

| Priority | Gap | Effort | Suggested first spec |
|----------|-----|--------|----------------------|
| P0 | ~~Gap 1 — No email delivery~~ (done) | Medium | Invite email via Brevo/outbox |
| P0 | ~~Gap 2 — No frontend UI~~ (done) | Large | Invite form + accept page |
| P1 | ~~Gap 3 — Expired status transition~~ (done) | Small | Background expiry job |
| P1 | ~~Gap 4 — List endpoint~~ (done) | Small | `GET /api/v1/school-invites` |
| P1 | ~~Gap 5 — Middleware as handler method~~ (done) | Small | Extract `requireSession` to standalone constructor |
| P2 | ~~Gap 6 — Resend functionality~~ (done) | Medium | `POST /api/v1/school-invites/:id/resend` |
| P2 | ~~Gap 7 — Pre-existing account requirement~~ (resolved — Option A) | — | Account-first model confirmed; no implementation needed |
| P3 | ~~Gap 8 — Minimal accept response~~ (done) | Small | Include school_id/role in accept response |
| P3 | ~~Gap 9 — O(N) Redis invalidation~~ (done) | Medium | User-scoped session key index |

**Suggested order:**
1. **Gap 5** (quick correctness fix, unblocks clean middleware pattern)
2. **Gap 1** (email delivery — makes the flow actually usable)
3. **Gap 4** (list endpoint — needed for UI)
4. **Gap 2** (frontend UI — depends on 1 and 4)
5. **Gap 3** (expired transitions — data hygiene)
6. **Gap 6** (resend — quality of life)
7. **Gap 7** (account-first confirmed — no implementation needed)
8. **Gap 8** (accept response polish)
9. **Gap 9** (Redis scalability — only if scale demands it)

---

## 4. Next Steps

Pick one gap from the backlog above. For each, we will:
1. Write a spec in `docs/specs/` describing target behavior.
2. Implement backend changes (migration, service, handler, routes).
3. Regenerate swagger + frontend types (`make generate-swag`, `make generate-frontend-types`).
4. Add frontend UI if applicable.
5. Add/extend tests.
6. Run `go test ./...` and `pnpm typecheck`.
7. Close the finding in this review.

Which gap would you like to start with?