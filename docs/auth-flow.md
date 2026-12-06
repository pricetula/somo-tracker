# Authentication Flow: Signup & Signin

## Overview

This document describes the complete OTP-based authentication flow for the Somotracker application. The system uses email-based OTP (One-Time Password) verification with optional Turnstile bot protection, supporting both new user signup (with onboarding) and existing user signin.

---

## Architecture

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   Frontend  │────▶│  BFF Proxy  │────▶│   Backend   │
│  (Next.js)  │     │  (Next.js)  │     │   (Go)      │
└─────────────┘     └─────────────┘     └─────────────┘
       │                                    │
       │  1. POST /api/auth/otp/request     │
       │  2. POST /api/auth/otp/verify      │
       │  3. POST /api/auth/onboard         │
       ▼                                    ▼
  ┌─────────┐                        ┌─────────────┐
  │ Browser │                        │  PostgreSQL │
  │ Cookies │                        │  + Redis    │
  └─────────┘                        └─────────────┘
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

1. Parse and validate the request body.
2. Normalize and validate the email using the canonical `email.NormalizeEmail` (trim whitespace, lowercase, and strip `+tag` aliases for known safe providers).
3. Require and verify Turnstile. Cloudflare upstream failure returns `bad_gateway`; verification failure returns `forbidden`.
4. Apply separate request-abuse counters (not provider-send budget).
5. Apply the provider-send budget only after request, email, and bot verification succeed.
6. In one database transaction, invalidate prior active challenges for the email, create the `login_challenge`, and create the encrypted `email_outbox` row.
7. Enqueue the outbox delivery work and return the generic response.

**Backend Response:**

```json
{
  "ok": true,
  "message": "If an account exists for this email, a code has been sent.",
  "challenge_id": "018f1e8a-7b3c-4d2e-9f1a-2b3c4d5e6f7a"
}
```

**Frontend:** Stores `challenge_id`, switches UI to "Verify code" step

---

### Step 2: OTP Verification (Frontend: `/login` - OTP Step)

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
2. Atomically claim the challenge: it is usable only when not expired, not used, not invalidated, and below its attempt limit. A conditional update ensures at most one concurrent request can claim a challenge.
3. Compute expected HMAC: `HMAC(EMAIL_HMAC_KEY, challenge_id || provided_code)`.
4. Constant-time compare with stored `code_mac`.
5. If invalid: atomically increment `attempt_count`, return `invalid_token`.
6. If valid: mark challenge `used_at = now`.
7. Look up user by `normalized_email`.
8. **If user NOT found (new user):**
   - `justCreated = true`
   - `sessionType = "temporary"` (30 min TTL)
   - `needsOnboarding = true`
9. **If user EXISTS:**
   - `justCreated = false`
   - `sessionType = "full"` (30 day TTL)
   - `needsOnboarding = false`
10. Generate session token (32 bytes hex).
11. Hash token: `SHA256(token)`.
12. Create `sessions` record:
    - `token_hash`
    - `user_id`, `organization_id`
    - `active_school_id` (NULL if multiple schools)
    - `session_type` ("temporary" or "full")
    - `expires_at`
13. Set cookies on response:
    - `__Host-session` (or `session` in dev) = raw token, HttpOnly, Secure, SameSite=Lax
    - `needs_onboarding` = "true" (if temporary), HttpOnly

**Backend Response:**

```json
{
  "ok": true,
  "message": "Code verified successfully.",
  "session_token": "a1b2c3d4e5f6...", // raw token (for reference)
  "needs_onboarding": true
}
```

**Frontend:** Receives response, cookies automatically set by browser via BFF proxy forwarding `Set-Cookie` headers. Checks `needs_onboarding`:

- If `true`: `router.replace('/onboarding')`
- If `false`: `router.replace('/dashboard')`

---

### Step 3: Onboarding (Frontend: `/onboarding`)

**Prerequisites:** Valid temporary session cookie + `needs_onboarding=true` cookie

**User Action:** Fills org name, school name, user name, clicks "Create organization & school"

**Frontend Request:**

```http
POST /api/auth/onboard
Content-Type: application/json
Cookie: session=<token>; needs_onboarding=true

{
  "organization_name": "Acme School District",
  "school_name": "Lincoln High School",
  "user_name": "Jane Doe"
}
```

**BFF Proxy:** Forwards to backend with session cookie

**Backend Processing** (`POST /api/v1/auth/onboard`):

1. Read `session` cookie → hash → lookup session
2. Validate: session exists, type = "temporary", user/organization/school/membership all active
3. In one transaction:
   - Update organization: name + `onboarding_completed_at = now()`
   - Update user: name = provided user_name
   - Create school with provided name and owner membership
   - Set the session's `active_school_id` to the new school
   - Revoke the temporary session being upgraded
   - Create a replacement full session with a 30-day expiry and rotated token
   - Revoke other temporary sessions for the same user (onboarding cannot be bypassed through a parallel browser session)
4. Deliver the replacement full-session token in the session cookie
5. Clear `needs_onboarding` cookie (MaxAge=-1)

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

### Step 4: Dashboard Access (Frontend: `/dashboard`)

**Proxy Check** (on every navigation):

1. Read `session` cookie
2. Read `needs_onboarding` cookie
3. **No session** → redirect `/login`
4. **Has session + needs_onboarding=true** → redirect `/onboarding`
5. **Has session + needs_onboarding=false** → allow access

---

## Flow 2: Existing User Signin

### Steps 1-2: Same as New User (Email → OTP Verify)

**Difference at Step 2:** User exists in database

- `justCreated = false`
- `sessionType = "full"` (30 day TTL)
- `needsOnboarding = false`
- No `needs_onboarding` cookie set

**Frontend:** After verify, `router.replace('/dashboard')` directly

---

## Flow 3: Returning User (Session Restore)

**Scenario:** User closes browser, returns later (or hard refresh)

**Request:** `GET /dashboard` (or any protected route)

**Proxy Check:**

1. Reads `session` cookie from request headers
2. Reads `needs_onboarding` cookie
3. **Cookie present, valid session** → allows access (no backend call)
4. **Cookie present, needs_onboarding=true** → redirects `/onboarding`
5. **No cookie** → redirects `/login`

**Backend Validation:** On every API call, backend middleware validates session:

- Hash token from cookie
- Lookup in `sessions` table
- Check `expires_at > now`, `revoked_at IS NULL`
- Return 401 if invalid

---

## Cookie Configuration

| Environment        | Cookie Name      | Secure  | Notes                     |
| ------------------ | ---------------- | ------- | ------------------------- |
| Development (HTTP) | `session`        | `false` | No `__Host-` prefix       |
| Production (HTTPS) | `__Host-session` | `true`  | Requires HTTPS, host-only |

**Session Cookie Attributes:**

- `HttpOnly: true` (JS cannot read)
- `SameSite: Lax`
- `Path: /`
- `MaxAge`: 30 min (temporary) or 30 days (full)

**Onboarding Flag Cookie:**

- Name: `needs_onboarding`
- Value: `"true"` or cleared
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
  email_verified_at TIMESTAMPTZ,      -- set on OTP verify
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

Rules:

- `code` is stable, lowercase `snake_case`.
- `message` is safe for clients and does not expose internal causes.
- `errors` is always present and maps a field name to one or more field-level messages.
- `request_id` and `details` are optional.
- Rate-limit and bot-defense responses also go through the central error handler and use this envelope.

| Code                 | HTTP | Scenario                       |
| -------------------- | ---- | ------------------------------ |
| `invalid_email`      | 400  | Malformed email                |
| `invalid_request`    | 400  | Missing Turnstile token        |
| `forbidden`          | 403  | Turnstile verification failed  |
| `bad_gateway`        | 502  | Turnstile upstream unavailable |
| `invalid_token`      | 401  | Wrong/expired/used OTP code    |
| `rate_limited`       | 429  | Too many requests              |
| `unauthenticated`    | 401  | No/missing session             |
| `invalid_request`    | 400  | Malformed request body         |

---

## Security Considerations

1. **Constant-time HMAC comparison** - prevents timing attacks
2. **Rate limiting** - per IP and per email (configured in backend)
3. **HMAC'd OTP storage** - code never stored in plaintext
4. **Session token hashing** - SHA256 stored, raw token only in cookie
5. **HttpOnly cookies** - XSS cannot steal session
6. **Secure cookies in prod** - `__Host-` prefix enforces HTTPS
7. **Turnstile bot protection** — `turnstile_token` required in OTP request body (400 if missing). Verified server-side via Cloudflare siteverify before any provider-send budget is consumed. Upstream failure → 502 `bad_gateway`; failed verification → 403 `forbidden`.
8. **Challenge expiration** - 10 min default
9. **Max attempts** - 5 default per challenge
10. **One-time use** - challenge marked used after verify

---

## Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `EMAIL_HMAC_KEY` | Yes | 32+ byte secret for OTP HMAC signing |
| `BREVO_API_KEY` | Yes | Brevo email provider API key |
| `BREVO_SENDER_EMAIL` | No | From email address |
| `BREVO_SENDER_NAME` | No | From display name |
| `TURNSTILE_SECRET_KEY` | Yes | Cloudflare Turnstile secret key (server-side only). Presence enables verification. |
| `TURNSTILE_EXPECTED_HOST` | Recommended | Expected hostname in Turnstile verification response |
| `SESSION_COOKIE_NAME` | Yes | Session cookie name (`session` dev, `__Host-session` prod) |
| `CORS_ORIGINS` | Yes | Comma-separated allowed CORS origins (Next.js frontend origin only) |
| `RATE_LIMIT_OTP_REQUEST_IP` | Yes | Max OTP requests per IP per 15 minutes |
| `RATE_LIMIT_OTP_REQUEST_EMAIL` | Yes | Max OTP requests per email per 15 minutes |
| `APP_ENV` | Yes | `development`, `test`, or `production` |
| `DATABASE_URL` | Yes | PostgreSQL connection string |
| `REDIS_URL` | Yes | Redis connection string |
| `PORT` | Yes | HTTP port the backend listens on |

All configuration values come from the environment at runtime via Doppler; `config.go` contains no fallback defaults and every required value is validated in `config.validate()` at startup (see `docs/secrets.md` and `AGENTS.md`).

OTP validity (10 min) and max attempts (5) are hardcoded in `config.OTPValidity()` and `config.OTPMaxAttempts()`.
