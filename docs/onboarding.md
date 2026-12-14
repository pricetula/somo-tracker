# Organization & School Onboarding

## Overview

Onboarding is the step that bridges a new user's first OTP-verified session to full application access. A new user who signs up for the first time receives a **temporary session** (30-minute TTL) with `needs_onboarding=true`. They must complete onboarding before accessing the dashboard.

Onboarding atomically:
1. Sets the organization name (replacing the JIT placeholder `org-{challenge_id[:8]}`)
2. Sets the user's display name
3. Creates a school under the organization
4. Adds the user as **owner** of the school
5. Upgrades the temporary session to a **full** session (30-day TTL) with token rotation
6. Seeds per-school configuration (grading bands, subjects, academic terms) if an education system is selected

---

## Flow Diagram

```mermaid
sequenceDiagram
    participant U as User
    participant F as Frontend (OnboardingForm)
    participant B as BFF Proxy (/api/auth/onboard)
    participant G as Backend (Go)
    participant DB as PostgreSQL

    U->>F: Fill org name, school name, user name, country, education system
    F->>B: POST /api/auth/onboard (session cookie)
    B->>G: POST /api/v1/auth/onboard
    G->>DB: Validate temporary session
    G->>DB: BEGIN TRANSACTION
    G->>DB: UPDATE organizations (name, onboarding_completed_at)
    G->>DB: UPDATE users (name)
    G->>DB: INSERT schools (name, country, education_system)
    G->>DB: INSERT user_schools (user, school, role=owner)
    G->>DB: REVOKE old temporary session
    G->>DB: INSERT new full session (active_school_id, extended TTL)
    alt Education system specified
        G->>DB: Seed school config (grading bands, subjects, terms)
    end
    G->>DB: COMMIT
    G-->>B: 200 + needs_onboarding=false
    B-->>F: Set full-session cookie, clear needs_onboarding cookie
    F-->>U: Redirect to /dashboard
```

---

## Prerequisites

- Valid **temporary session** cookie (`__Host-session` prod / `session` dev)
- `needs_onboarding=true` cookie set
- Frontend onboarding page: `/onboarding`

The proxy middleware (`frontend/src/proxy.ts`) enforces this: any non-public route accessed with a temporary session redirects to `/onboarding`.

---

## Request

**Endpoint:** `POST /api/auth/onboard` (BFF proxy) → `POST /api/v1/auth/onboard` (backend)

```http
POST /api/auth/onboard
Content-Type: application/json
Cookie: session=<token>; needs_onboarding=true

{
  "organization_name": "Acme School District",
  "school_name": "Lincoln High School",
  "user_name": "Jane Doe",
  "country_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "education_system_id": "f1e2d3c4-b5a6-9788-7654-3210fedcba09"
}
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `organization_name` | string | Yes | Max 255 chars |
| `school_name` | string | Yes | Max 255 chars |
| `user_name` | string | Yes | Max 255 chars |
| `country_id` | UUID | Yes | Must reference an existing country (seed data) |
| `education_system_id` | UUID | Yes | Must reference an existing education system (seed data) |

**Validation** (Zod schema `onboardSchema` in `frontend/src/features/auth/schemas/onboard.schema.ts`):
- All fields required, min 1 character
- UUID fields validated via backend `uuid.Parse`

---

## Response

### Success

```http
HTTP 200 OK
Content-Type: application/json
Set-Cookie: needs_onboarding=; Max-Age=-1; Path=/
Set-Cookie: __Host-session=<new-full-token>; Path=/; HttpOnly; Secure; SameSite=Lax

{
  "ok": true,
  "message": "Onboarding complete",
  "needs_onboarding": false
}
```

### Errors

| Status | Code | Condition |
|--------|------|-----------|
| 401 | `UNAUTHENTICATED` | No session cookie or invalid session |
| 400 | `INVALID_REQUEST` | Session is not temporary (already onboarded) |
| 400 | `VALIDATION_FAILED` | Missing or invalid fields |
| 429 | `RATE_LIMITED` | Too many onboarding attempts (per user or per IP) |
| 500 | `INTERNAL_ERROR` | Unexpected server error |

---

## Backend Behavior (Atomic Transaction)

All onboarding mutations run in a **single database transaction**. If any step fails, the entire transaction is rolled back — no partial org/school/user state is left behind.

### Step-by-step

1. **Session validation**
   - Read `session` cookie, SHA-256 hash the token
   - Look up session in `sessions` table
   - Session must exist, not be revoked, not be expired
   - `session_type` must be `"temporary"` (400 if `"full"`)

2. **Rate limiting**
   - Per-user limit: `RATE_LIMIT_ONBOARD_USER_PER_MIN`
   - Per-IP limit: `RATE_LIMIT_ONBOARD_IP_PER_MIN`

3. **Update organization**
   - `name` = provided `organization_name`
   - `onboarding_completed_at = NOW()`

4. **Update user**
   - `name` = provided `user_name`

5. **Create school**
   - Under the user's organization
   - `name` = provided `school_name`
   - `country_id` and `education_system_id` as provided
   - `status = "ACTIVE"`

6. **Create user-school membership**
   - User is added as **owner** (`role = 'owner'`, `status = 'ACTIVE'`)

7. **Session rotation**
   - Revoke the old temporary session (`revocation_reason = 'onboarded'`)
   - Generate a new session token (32 bytes hex)
   - Create new `full` session with `active_school_id` = new school
   - Extended expiry (30-day TTL)

8. **School config seeding** (if `education_system_id` is provided)
   - Seed per-school configuration: grading bands, subjects, academic terms
   - Runs inside the same transaction for atomicity

9. **Commit** — all changes become durable together

---

## Frontend Implementation

**Page:** `frontend/src/app/onboarding/page.tsx` → renders `OnboardingForm`

**Component:** `frontend/src/features/auth/components/onboarding-form.tsx`

**Hook:** `frontend/src/features/auth/hooks/use-onboard.ts` (TanStack Query mutation)

**API:** `frontend/src/features/auth/api/auth.api.ts` → `onboard()` function

**Validation Schema:** `frontend/src/features/auth/schemas/onboard.schema.ts`

**Form Fields (in order):**
1. Organization name (text input)
2. School name (text input)
3. Your name (text input)
4. Country (combobox — populated from seed data via `useCountries()`)
5. Education system (combobox — populated from seed data via `useEducationSystems()`)

**On Submit:**
- Calls `onboardMutation.mutateAsync(values)`
- On success: frontend redirects to `/` (dashboard) — handled by proxy middleware detecting `needs_onboarding=false`
- On error: displays error message below the form

**Disabled state:** All fields and submit button are disabled while `isPending` is true.

---

## Session State Transition

| Before Onboarding | After Onboarding |
|-------------------|------------------|
| `session_type = "temporary"` | `session_type = "full"` |
| TTL: 30 minutes | TTL: 30 days |
| `active_school_id = NULL` | `active_school_id = <new school>` |
| `needs_onboarding=true` cookie set | `needs_onboarding` cookie cleared |
| Token: temporary (will be revoked) | Token: new full session (rotated) |

The old temporary session is revoked with reason `"onboarded"`. This prevents a user from maintaining a temporary session alongside the new full session (privilege elevation security).

---

## Database Schema Changes

| Table | Action |
|-------|--------|
| `organizations` | `name` updated, `onboarding_completed_at` set |
| `users` | `name` updated |
| `schools` | New row inserted |
| `user_schools` | New row inserted (user → school, role=owner) |
| `sessions` | Old temporary session revoked; new full session inserted |
| `school_configs` (optional) | Seeded if education system specified |

---

## Related Documents

| Document | Description |
|----------|-------------|
| `docs/auth-flow.md` | Complete auth flow including onboarding as Step 3 |
| `docs/specs/003-auth-onboard.md` | Spec: Onboard endpoint contract |
| `docs/adr/0001-authentication-architecture.md` | ADR: Authentication architecture |
| `docs/adr/0007-table-driven-education-configuration.md` | ADR: Education system configuration |
| `docs/adr/0008-per-school-configuration-overrides.md` | ADR: Per-school config overrides |
| `docs/local-dev.md` | Local development runbook (Step 7: Verify End-to-End) |
