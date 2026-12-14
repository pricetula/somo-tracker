# Authentication Flow: Signup & Signin

## Overview

This document describes the complete OTP-based authentication flow for the Somotracker application. The system uses email-based OTP (One-Time Password) verification with optional Cloudflare Turnstile bot protection, supporting both new user signup (with onboarding) and existing user signin.

---

## Architecture

```mermaid
sequenceDiagram
    participant U as User
    participant F as Frontend (Next.js)
    participant B as BFF Proxy (Next.js API routes)
    participant G as Backend (Go Fiber)
    participant DB as PostgreSQL
    participant R as Redis
    participant E as Brevo (Email)

    U->>F: Enter email + Turnstile on /login
    F->>B: POST /api/auth/otp/request
    B->>G: POST /api/v1/auth/otp/request
    G->>DB: Create login_challenge + email_outbox (tx)
    G->>R: Rate limit counters
    G->>E: Enqueue OTP email (outbox worker)
    G-->>B: 200 + challenge_id
    B-->>F: 200 + challenge_id
    F-->>U: Show "Verify code" step

    U->>F: Enter 6-digit code
    F->>B: POST /api/auth/otp/verify
    B->>G: POST /api/v1/auth/otp/verify
    G->>DB: Verify HMAC, look up/create user
    alt New user (JIT)
        G->>DB: Create org + user (temporary session)
        G-->>B: needs_onboarding=true
    else Existing user
        G-->>B: needs_onboarding=false
    end
    B-->>F: Set session cookie, needs_onboarding cookie
    F-->>U: Redirect /onboarding or /dashboard

    alt Onboarding
        U->>F: Fill org/school/user details
        F->>B: POST /api/auth/onboard
        B->>G: POST /api/v1/auth/onboard
        G->>DB: Update org/user, create school, upgrade session (tx)
        G-->>B: needs_onboarding=false
        B-->>F: Set full-session cookie, clear flag
        F-->>U: Redirect /dashboard
    end
```

---

## Flow 1: New User Signup (First Time)

### Step 1: Email Entry + Turnstile (Frontend: `/login`)

**User Action:** Enters email, completes Turnstile challenge, clicks "Send code"

**Frontend Request:**

```http
POST /api/auth/otp/request
Content-Type: application/json
Cookie: (none)

{
  "email": "user@example.com",
  "turnstile_token": "cf-turnstile-response-token"
}
```

**BFF Proxy** (`/api/auth/otp/request` → `/api/v1/auth/otp/request`):

- Forwards request to backend with `credentials: include`
- No session cookie exists yet

**Backend Processing** (`POST /api/v1/auth/otp/request`):

1. Parse and validate the request body (email + Turnstile token required).
2. Normalize email (`email.NormalizeEmail`: trim, lowercase).
3. Require and verify Turnstile with Cloudflare Siteverify. Upstream failure → `bad_gateway` (502); failed verification → `forbidden` (403).
4. Apply separate request-abuse counters per normalized email and client IP.
5. Apply the provider-send budget only after request, email, and Turnstile verification succeed.
6. In one database transaction: invalidate prior active challenges for the email, create the `login_challenge`, and create the encrypted `email_outbox` row.
7. Return the generic response — **never reveals whether the account exists**.

**Backend Response:**

```json
{
  "ok": true,
  "message": "If an account exists for this email, a code has been sent.",
  "challenge_id": "018f1e8a-7b3c-4d2e-9f1a-2b3c4d5e6f7a"
}
```

**Frontend:** Stores `challenge_id`, switches UI to "Verify code" step.

---

### Step 2: OTP Verification (Frontend: `/login` — OTP Step)

**User Action:** Enters 6-digit code, clicks "Verify"

**Frontend Request:**

```http
POST /api/auth/otp/verify
Content-Type: application/json
Cookie: (none)

{
  "challenge_id": "018f1e8a-7b3c-4d2e-9f1a-2b3c4d5e6f7a",
  "code": "123456"
}
```

**Backend Processing** (`POST /api/v1/auth/otp/verify`):

1. Look up challenge by `challenge_id`.
2. Atomically claim the challenge: usable only when not expired, not used, not invalidated, and below its attempt limit.
3. Compute expected HMAC: `HMAC-SHA256(EMAIL_HMAC_KEY, challenge_id || provided_code)`.
4. Constant-time compare with stored `code_mac`.
5. If invalid: atomically increment `attempt_count`, return `invalid_token` (401).
6. If valid: mark challenge `used_at = now`.
7. Look up user by `normalized_email`.

**Case A — User NOT found (new user):**
- `justCreated = true`
- `sessionType = "temporary"` (30-minute TTL)
- `needsOnboarding = true`
- JIT provision: create organization named `org-{challenge_id[:8]}`, create user with placeholder names (email used as name), mark user active
- **No school is created during JIT** — school is created during onboarding (Step 3)

**Case B — User EXISTS:**
- `justCreated = false`
- `sessionType = "full"` (30-day TTL)
- `needsOnboarding = false`

8. Generate session token (32 bytes hex → 64 char string).
9. Hash token: `SHA256(token)`.
10. Create `sessions` record:
    - `token_hash`, `user_id`, `organization_id`
    - `active_school_id` (NULL if user has multiple schools; auto-selected if exactly one)
    - `session_type` ("temporary" or "full")
    - `expires_at`
11. Set cookies on response:
    - `__Host-session` (prod) or `session` (dev) = raw token, HttpOnly, Secure (prod), SameSite=Lax, Path=/
    - `needs_onboarding` = "true" (if temporary session)

**Backend Response:**

```json
{
  "ok": true,
  "message": "Code verified successfully.",
  "needs_onboarding": true
}
```

**Frontend:** Cookies automatically set by browser via BFF proxy forwarding `Set-Cookie` headers. Checks `needs_onboarding`:
- If `true`: `router.replace('/onboarding')`
- If `false`: `router.replace('/dashboard')`

---

### Step 3: Onboarding (Frontend: `/onboarding`)

**Prerequisites:** Valid temporary session cookie + `needs_onboarding=true` cookie

**User Action:** Fills org name, school name, user name, country, education system, clicks "Create organization & school"

**Frontend Request:**

```http
POST /api/auth/onboard
Content-Type: application/json
Cookie: session=<token>; needs_onboarding=true

{
  "organization_name": "Acme School District",
  "school_name": "Lincoln High School",
  "user_name": "Jane Doe",
  "country_id": "uuid",
  "education_system_id": "uuid"
}
```

**BFF Proxy:** Forwards to backend with session cookie and `X-Client-IP` for rate limiting.

**Backend Processing** (`POST /api/v1/auth/onboard`):

1. Read `session` cookie → hash → lookup session
2. Validate: session exists, type = "temporary", not expired, not revoked
3. Rate limit per user and per IP
4. In **one atomic transaction**:
   - Update organization: name + `onboarding_completed_at = now()`
   - Update user: `name` = provided user_name
   - Create school under the organization with the provided name, country, and education system
   - Add the user as **owner** of the new school (`user_schools` membership, role=owner)
   - Revoke the old temporary session (token rotation on privilege elevation)
   - Generate a new session token, hash it, create a replacement **full** session with extended expiry and `active_school_id` = new school
   - Seed per-school configuration (grading bands, subjects, academic terms) if education system is specified
5. Set the new full-session cookie with extended expiry
6. Clear `needs_onboarding` cookie (MaxAge=-1)

**Backend Response:**

```json
{
  "ok": true,
  "message": "Onboarding complete",
  "needs_onboarding": false
}
```

**Frontend:** `router.replace('/dashboard')`

---

### Step 4: Dashboard Access (Frontend: `/` or `/dashboard`)

**Proxy Middleware** (`frontend/src/proxy.ts`) — cookie-presence check only, zero backend calls:

1. Read `session` cookie
2. Read `needs_onboarding` cookie
3. **No session** → redirect `/login`
4. **Has session + `needs_onboarding=true`** → redirect `/onboarding`
5. **Has session + `needs_onboarding=false`** → allow access (root `/` is the dashboard)

**Backend Validation:** On every API call, session middleware validates:
- Hash token from cookie → lookup in `sessions` table
- Check `expires_at > now`, `revoked_at IS NULL`
- Revalidate user/organization/school are ACTIVE
- Return 401 if invalid

---

## Flow 2: Existing User Signin

Steps 1-2 are the same as new user signup. The difference at Step 2:

- `justCreated = false` (user found in database)
- `sessionType = "full"` (30-day TTL)
- `needsOnboarding = false`
- No `needs_onboarding` cookie set
- Frontend redirects directly to `/dashboard`

---

## Flow 3: Returning User (Session Restore)

**Scenario:** User closes browser, returns later (or hard refresh)

**Request:** `GET /` (or any protected route)

**Proxy Check:**

1. Reads `session` cookie from request headers
2. Reads `needs_onboarding` cookie
3. Cookie present, valid session → allows access (no backend call)
4. Cookie present, `needs_onboarding=true` → redirects `/onboarding`
5. No cookie → redirects `/login`

**Backend Validation:** On every API call, backend middleware validates the session as described in Step 4 above.

---

## Cookie Configuration

| Environment      | Cookie Name      | Secure  | Notes                         |
|------------------|------------------|---------|-------------------------------|
| Development (HTTP) | `session`        | `false` | No `__Host-` prefix           |
| Production (HTTPS) | `__Host-session` | `true`  | Requires HTTPS, host-only     |

**Session Cookie Attributes:**
- `HttpOnly: true` (JS cannot read)
- `SameSite: Lax`
- `Path: /`
- `MaxAge`: 30 min (temporary) or 30 days (full)

**Onboarding Flag Cookie:**
- Name: `needs_onboarding`
- Value: `"true"` or cleared (MaxAge=-1)
- `HttpOnly: true`
- Same attributes as session cookie

---

## Database Schema (Relevant Tables)

```sql
-- Login challenge (OTP)
CREATE TABLE login_challenges (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  email_normalized TEXT NOT NULL,
  code_mac BYTEA NOT NULL,           -- HMAC(secret, id || code)
  expires_at TIMESTAMPTZ NOT NULL,
  attempt_count INT DEFAULT 0,
  max_attempts INT DEFAULT 5,
  used_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Sessions
CREATE TABLE sessions (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  token_hash BYTEA NOT NULL UNIQUE,  -- SHA256(raw_token)
  user_id UUID NOT NULL REFERENCES users(id),
  organization_id UUID NOT NULL REFERENCES organizations(id),
  active_school_id UUID REFERENCES schools(id),
  session_type TEXT NOT NULL DEFAULT 'full' CHECK (session_type IN ('temporary','full')),
  created_at TIMESTAMPTZ DEFAULT NOW(),
  expires_at TIMESTAMPTZ NOT NULL,
  revoked_at TIMESTAMPTZ,
  revocation_reason TEXT
);

-- Users
CREATE TABLE users (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  organization_id UUID NOT NULL REFERENCES organizations(id),
  email TEXT NOT NULL,
  normalized_email TEXT NOT NULL UNIQUE,
  name TEXT,                          -- set during onboarding
  status user_status DEFAULT 'ACTIVE',
  created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Organizations
CREATE TABLE organizations (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  name TEXT NOT NULL UNIQUE,
  onboarding_completed_at TIMESTAMPTZ,  -- set on onboarding
  status org_status DEFAULT 'ACTIVE'
);

-- Schools
CREATE TABLE schools (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  organization_id UUID NOT NULL REFERENCES organizations(id),
  name TEXT NOT NULL,
  country_id UUID REFERENCES countries(id),
  education_system_id UUID REFERENCES education_systems(id),
  status school_status DEFAULT 'ACTIVE',
  created_at TIMESTAMPTZ DEFAULT NOW()
);

-- User-school membership
CREATE TABLE user_schools (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  organization_id UUID NOT NULL,
  user_id UUID NOT NULL REFERENCES users(id),
  school_id UUID NOT NULL REFERENCES schools(id),
  role TEXT NOT NULL DEFAULT 'owner', -- owner, teacher, viewer, etc.
  status membership_status DEFAULT 'ACTIVE',
  created_at TIMESTAMPTZ DEFAULT NOW()
);
```

---

## Error Responses

All non-2xx responses use the canonical error envelope (`docs/specs/019-backend-production-contract.md` §1):

```json
{
  "code": "invalid_request",
  "message": "human-readable failure description",
  "errors": {},
  "request_id": "optional-correlation-id",
  "details": {}
}
```

| Code                 | HTTP | Scenario                              |
|----------------------|------|---------------------------------------|
| `invalid_email`      | 400  | Malformed email                       |
| `invalid_request`    | 400  | Missing Turnstile token, bad body     |
| `forbidden`          | 403  | Turnstile verification failed         |
| `bad_gateway`        | 502  | Turnstile upstream unavailable        |
| `invalid_token`      | 401  | Wrong/expired/used OTP code           |
| `rate_limited`       | 429  | Too many requests (email/IP/global)   |
| `unauthenticated`    | 401  | No/missing session                    |
| `invalid_request`    | 400  | Session is not temporary (onboard)    |

---

## Security Considerations

1. **Constant-time HMAC comparison** — prevents timing attacks on OTP verification
2. **Rate limiting** — per IP and per email, configured via env vars
3. **HMAC'd OTP storage** — code never stored in plaintext
4. **Session token hashing** — SHA256 stored, raw token only in cookie
5. **HttpOnly cookies** — XSS cannot steal session
6. **Secure cookies in prod** — `__Host-` prefix enforces HTTPS
7. **Turnstile bot protection** — `turnstile_token` required in OTP request body (400 if missing). Verified server-side via Cloudflare before any provider-send budget is consumed. Upstream failure → 502; failed verification → 403.
8. **Challenge expiration** — 10-minute default validity
9. **Max attempts** — 5 default per challenge
10. **One-time use** — challenge marked used after successful verify
11. **No account enumeration** — OTP request returns identical generic response regardless of email existence
12. **Token rotation on onboarding** — temporary session revoked, new full session created with rotated token

---

## Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `EMAIL_HMAC_KEY` | Yes | 32+ byte secret for OTP HMAC signing |
| `BREVO_API_KEY` | Yes | Brevo email provider API key |
| `BREVO_SENDER_EMAIL` | No | From email address |
| `BREVO_SENDER_NAME` | No | From display name |
| `TURNSTILE_SECRET_KEY` | Yes | Cloudflare Turnstile secret key (server-side only) |
| `TURNSTILE_EXPECTED_HOST` | Recommended | Expected hostname in Turnstile verification response |
| `SESSION_COOKIE_NAME` | Yes | Session cookie name (`session` dev, `__Host-session` prod) |
| `CORS_ORIGINS` | Yes | Comma-separated allowed CORS origins |
| `RATE_LIMIT_OTP_REQUEST_IP` | Yes | Max OTP requests per IP per 15 min |
| `RATE_LIMIT_OTP_REQUEST_EMAIL` | Yes | Max OTP requests per email per 15 min |
| `APP_ENV` | Yes | `development`, `test`, or `production` |
| `DATABASE_URL` | Yes | PostgreSQL connection string |
| `REDIS_URL` | Yes | Redis connection string |
| `PORT` | Yes | HTTP port the backend listens on |

All configuration values come from the environment at runtime via Doppler; `config.go` contains no fallback defaults and every required value is validated in `config.validate()` at startup (see `docs/secrets.md` and `AGENTS.md`).

---

## Related Documents

| Document | Description |
|----------|-------------|
| `docs/adr/0001-authentication-architecture.md` | ADR: Authentication architecture decisions |
| `docs/specs/001-auth-otp-request.md` | Spec: OTP request endpoint |
| `docs/specs/002-auth-otp-verify.md` | Spec: OTP verify endpoint |
| `docs/specs/003-auth-onboard.md` | Spec: Onboard endpoint |
| `docs/specs/004-auth-session.md` | Spec: Session endpoint |
| `docs/onboarding.md` | Deep-dive: Organization & school onboarding |
| `docs/local-dev.md` | Local development runbook (includes Step 7: Verify End-to-End) |
| `docs/deployment.md` | Deployment overview (production cookie considerations) |
