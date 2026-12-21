# Changelog

All notable changes to somo-tracker are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Chores
- **chore:** add release governance structure — CODEOWNERS, RELEASE.md, GitHub Release workflow, CI on `develop` pushes

## [v0.1.0]

### Features
- **feat:** accept pending school invite during OTP verification and polish invitations UI
  - Add `GetPendingSchoolInviteByEmail` store method + interface + mocks
  - `VerifyOTP` checks for a pending invite when provisioning a new user; if found, creates the user in the inviter's org/school atomically (user + membership + accept invite in a transaction) and skips onboarding; otherwise falls back to standard JIT provisioning
  - Open invite form in a sheet overlay instead of a full page
  - Rename "Invites" → "Invitations"; add Invitations link to sidebar Users group
  - Pass search params through school-invites API route
  - Point invites API client at `/api/school-invites`

- **feat:** O(1) Redis session cache invalidation via user-scoped index (Gap 9)
  - Replace O(N) Redis SCAN of all `session:*` keys with O(M) lookup using a `user:sessions:<userID>` index set
  - `setCachedSession` adds token hash to user's session set with matching TTL
  - `invalidateUserSessionCache` uses SMembers on the index set instead of Scan

- **feat:** include school_id and role in accept invite response (Gap 8)
  - `AcceptInvite` now returns `school_id` and `role` so the frontend can redirect to the correct school dashboard

- **feat:** add resend school invite endpoint (Gap 6)
  - POST `/api/v1/school-invites/:id/resend` regenerates the invite token, resets expiry, and re-sends the invite email
  - Only pending or expired invites can be re-sent; only the inviter or a school owner can resend

- **feat:** expire pending school invites after TTL (Gap 3)
  - Background job transitions pending school invites to 'expired' status when `expires_at` has passed (5-minute ticker)

- **feat:** add invite form and accept-invite frontend UI (Gap 2)
  - `createInvite`, `acceptInvite` API functions; TanStack Query keys and hooks; Zod validation schema
  - Invite member page and accept invite page (token from URL)

- **feat:** add list school invites endpoint with cursor pagination (Gap 4)
  - GET `/api/v1/school-invites` with cursor-based pagination, email search, and status filtering
  - DataTable-based table, status multi-select filter, cursor encoding/decoding (base64 RFC3339\|id)

- **feat:** send invite emails via Brevo when creating school invites (Gap 1)
  - `SendInvite` method on Brevo sender with HTML/text email templates
  - `AppURL` config field for email accept links

- **feat:** add school invite flow for onboarding new members (#349)
- **feat:** include active school role in session cache and /me response (#348)
- **feat:** add end-to-end integration test for school creation and async seeding (#347)
- **feat:** seed school configuration asynchronously via outbox (#345, #346)
- **feat:** add theme switcher with light/dark/system modes
- **feat:** replace sample sidebar nav with school-domain groups
- **feat:** add /auth/me endpoint and user details in sidebar
- **feat:** seed school config when creating a school
- **feat:** show label on country/education system comboboxes and use them on create school form
- **feat:** refactor schools feature and update authorized layout
- **feat:** add intercepting overlay route for Add school dialog
- **feat:** replace schools config endpoints with RESTful school resources
- **feat:** replace team-switcher with school-switcher in app sidebar
- **feat:** add sidebar component implementation
- **feat(backend):** extract botDefenseMiddleware into composable platform middleware
- **feat:** add missing backend configs and fix frontend Dockerfile user
- **feat:** add (authorized) route group with sidebar-07 layout

### Bug Fixes
- **fix:** resolve login/onboarding 404 from strict parallel-route matching (#361)
- **fix:** cleanup invite flow — remove dead code and unused queries; fix duplicate error check in AcceptInvite; update outdated comment; fix swagger annotation for accept response
- **fix:** extract requireSession middleware from InviteHandler to SessionResolver
- **fix:** handle invite edge cases — concurrent accept, existing membership, school status (#351)
- **fix:** wrap schools DataTable in Suspense boundary for useSearchParams
- **fix:** add BFF proxy route for GET /api/auth/me
- **fix:** wrap AvatarFallback in Avatar.Root in NavUser
- **fix:** set data table base font size to text-xs
- **fix:** set app base font size to 12px
- **fix:** remove text-* classes from data table components
- **fix:** remove text classes from schools page heading
- **fix:** unwrap params Promise in Next.js 16 school config route
- **fix:** align Next.js 16 route handler params typing
- **fix:** open Add school via intercepting overlay route instead of full page
- **fix:** remove debug logging from session resolver and api client
- **fix:** correct GetUserByID column name and add store integration tests
- **fix:** frontend uses TanStack Query hooks with BFF proxy instead of raw fetch in components
- **fix:** show loading state in SchoolSwitcher instead of null
- **fix:** suppress eslint warning for hard refresh in school switcher
- **fix:** correct school API URLs to use education prefix
- **fix:** prevent infinite redirects by using /api/v1/auth/session endpoint
- **fix:** do not block on preliminary risk in RequireTurnstile middleware
- **fix:** enforce Doppler-only config, prohibit .env files
- **fix:** redirect to dashboard after successful onboarding
- **fix:** pass CMD args correctly in frontend entrypoint
- **fix:** run frontend dev container as non-root with entrypoint chown
- **fix:** run frontend dev container as root to fix volume permissions

### Documentation
- **docs:** confirm Gap 7 account-first model decision — account-first model is intentional; invitee must already have an account in the same organization before accepting an invite
- **docs:** add middleware architecture guidelines to AGENTS.md
- **docs(review):** mark all APIARCH findings as closed
- **docs(api):** document validation invocation rules
- **docs(api):** document rate limit stack middleware ordering and cumulative limits

### Performance
- **perf(api):** add runtime Content-Type validation middleware
- **perf(api):** step-up bot defense — only challenge high-risk requests

### Refactoring
- **refactor:** split sqlc into per-domain DDD packages
- **refactor:** reorganize backend into DDD packages
- **refactor:** flatten API routes, remove deep nesting
- **refactor:** finish DDD cleanup for schools seeding and auth store (#317)
- **refactor:** remove session redirect logic from auth pages
- **refactor:** remove sidebar implementation from authorized layout
- **refactor(api):** extract bot defense pipeline into middleware
- **refactor:** remove school configuration editing from frontend

### Testing
- **test:** fill invite flow test gaps and add BFF proxy routes
- **test:** add comprehensive invite flow error-path coverage
- **test:** add invite service and handler tests (#350)

### Style
- **style:** apply gofmt to resolve pre-existing formatting drift

### Debug
- **debug:** add session cookie lookup logging to api-client
- **debug:** add session resolver debug logging to identify 401 cause
