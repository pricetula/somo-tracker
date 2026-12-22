# Frontend Architecture

## Purpose

Describes the Somotracker frontend architecture: the Next.js BFF proxy pattern, feature-slice
organization, state management, error handling, and generated API types. This is an orientation
guide for frontend developers, not a normative contract.

## High-Level Architecture

```
Browser
  │
  ▼
Next.js App Router (port 3000)
  ├─ Server Components (pages, layouts)
  ├─ API Routes (BFF proxy → Go backend)
  └─ Client Components (interactive UI)
  │  HTTP + cookies (HttpOnly session)
  ▼
Go Backend API (port 3030)
  │  /api/v1/*
  ▼
PostgreSQL 18 + Redis 7
```

### BFF Proxy Pattern

All browser-to-backend traffic flows through Next.js API routes under
`frontend/src/app/api/`. The BFF:

1. **Proxies requests** to the Go backend at `API_URL` (e.g. `https://api.somotracker.com`).
2. **Forwards `Set-Cookie` headers** from the Go backend to the browser (HttpOnly session cookie).
3. **Forwards `X-Client-IP`** to the backend for rate limiting (see ADR-0029).
4. **Forwards `BFF_SERVICE_SECRET`** so the Go backend authenticates the BFF (not direct public
   URL access).
5. **Adds rate-limit headers** from backend responses to the browser response.

### Route Mapping

| Frontend BFF Route | Backend Route | Purpose |
|-------------------|---------------|---------|
| `/api/auth/otp/request` | `POST /api/v1/auth/otp/request` | Request OTP code |
| `/api/auth/otp/verify` | `POST /api/v1/auth/otp/verify` | Verify OTP code |
| `/api/auth/onboard` | `POST /api/v1/auth/onboard` | Create org, school, user |
| `/api/auth/session` | `GET /api/v1/auth/session` | Check session |
| `/api/auth/me` | `GET /api/v1/auth/me` | Get current user |
| `/api/auth/logout` | `POST /api/v1/auth/logout` | Log out |
| `/api/auth/recovery` | `POST /api/v1/auth/recovery` | Account recovery |
| `/api/schools` | `GET/POST /api/v1/schools` | School management |
| `/api/schools/[schoolId]` | `GET/PUT/DELETE /api/v1/schools/{id}` | Single school |
| `/api/schools/active` | `POST /api/v1/schools/active` | Set active school |
| `/api/schools/grading-bands` | `PUT /api/v1/schools/grading-bands` | Grading config |
| `/api/schools/subjects` | `GET/PUT /api/v1/schools/subjects` | Subject config |
| `/api/systems` | `GET /api/v1/systems` | Education systems |
| `/api/systems/[id]` | `GET /api/v1/systems/{id}` | Single system |
| `/api/countries` | `GET /api/v1/countries` | Country list |
| `/api/academic-years` | `GET/POST /api/v1/academic-years` | Academic years |
| `/api/academic-years/[yearId]` | `GET/PUT/DELETE /api/v1/academic-years/{id}` | Single year |
| `/api/terms` | `GET/POST /api/v1/terms` | Academic terms |
| `/api/terms/[termId]` | `GET/PUT/DELETE /api/v1/terms/{id}` | Single term |
| `/api/school-invites` | `GET/POST /api/v1/school-invites` | School invitations |
| `/api/school-invites/[id]` | `GET/DELETE /api/v1/school-invites/{id}` | Single invite |
| `/api/school-invites/[id]/resend` | `POST /api/v1/school-invites/{id}/resend` | Resend invite |
| `/api/school-invites/accept` | `POST /api/v1/school-invites/accept` | Accept invite |
| `/api/users` | `GET /api/v1/auth/users` | User management |
| `/api/readyz` | `GET /readyz` | Readiness check |

> **Note:** The backend registers school routes under `/api/v1/education/schools/...` at runtime
> (per BACKEND-018 fix), but the Swagger spec and frontend types use `/api/v1/schools/...`. The
> BFF proxy maps between these. Verify this mapping after any route changes.

## Directory Structure

```
frontend/src/
  app/
    layout.tsx              # Root layout (providers, fonts)
    globals.css             # Global Tailwind styles
    (public)/               # Public routes (no auth)
      login/page.tsx        # OTP login page
      onboarding/page.tsx   # Org/school onboarding
    (authorized)/           # Authenticated routes
      layout.tsx            # Authorized layout (sidebar, school switcher)
      page.tsx              # Dashboard redirect
      admins/page.tsx       # Admin view
      owners/page.tsx       # Owner view
      teachers/page.tsx     # Teacher view
      viewers/page.tsx      # Viewer view
      schools/
        page.tsx            # School list
        add/page.tsx        # Add school
      users/
        add/page.tsx        # Add user
      invites/
        page.tsx            # Invite list
        add/page.tsx        # Send invite
        accept/
          page.tsx          # Accept invite page
      settings/page.tsx     # School settings
      ui/page.tsx           # UI showcase
    api/                    # BFF API routes (see route mapping above)
      auth/
      schools/
      systems/
      countries/
      terms/
      academic-years/
      school-invites/
      users/
  components/
    ui/                     # Shadcn UI primitives (button, input, dialog, etc.)
    shared/
      app-sidebar/          # Navigation sidebar
      authorized-layout/    # Layout wrapper for authorized pages
      data-table/           # Reusable data table component
    logout-button.tsx       # Logout button component
  features/
    auth/                   # Auth feature slice
      api/                  # API calls
      components/           # Auth components
      hooks/                # Auth hooks (useSession, useOTP)
      schemas/              # Zod validation schemas
      types/                # TypeScript types
    countries/              # Countries feature
    education-systems/      # Education systems feature
    schools/                # Schools feature
    students/               # Students feature (planned)
  lib/
    api/
      client.ts             # Central API client (fetch wrapper)
      generated/
        api.ts              # Generated from backend OpenAPI spec — NEVER hand-edit
    validation/             # Shared validation helpers
    utils.ts                # Utility functions
```

## Feature Slice Pattern

Each feature under `frontend/src/features/` follows a consistent structure:

```
features/{feature-name}/
  api.ts                    # API client functions (calls BFF routes)
  components/               # Feature-specific UI components
  hooks/                    # React hooks (useQuery, useMutation)
  schemas/                  # Zod schemas for form validation
  types/                    # TypeScript interfaces and types
```

**Rules:**
- Features import API types from `src/lib/generated/api.ts` (never hand-edit).
- Features call BFF API routes, never the Go backend directly.
- Features use Zod schemas for form validation before API calls.
- Features do not import from other features directly — shared code goes in `src/lib/` or
  `src/components/shared/`.

## Generated API Types

Frontend API types are generated from the backend OpenAPI spec:

```
backend/docs/swagger.json  →  frontend/src/lib/generated/api.ts
```

**Commands:**
- `make generate-swag` — Regenerate `backend/docs/swagger.json` and `swagger.yaml`
- `make generate-frontend-types` — Regenerate `frontend/src/lib/generated/api.ts`
- `make generate-check` — Fails if generated types have uncommitted changes

**Rules:**
- Never hand-edit `frontend/src/lib/generated/api.ts`.
- Add swagger annotations (`@Router`, `@Summary`, `@Param`, `@Success`) to new or changed
  backend handler endpoints.
- Commit regenerated artifacts before pushing (`generate-check` runs in pre-push hook).

## State Management

### Server State

- React Server Components fetch data directly from BFF API routes.
- Client components use `useSWR` or `useQuery` (TanStack Query) for cached server state.
- Session state is managed via HttpOnly cookies — the frontend does not store tokens in
  localStorage.

### Client State

- Active school selection is managed in a React context (sidebar school switcher).
- Form state uses React Hook Form with Zod validation.
- UI state (modals, dropdowns) uses local component state.

## Error Handling

### API Client

`src/lib/api/client.ts` provides a centralized `fetch` wrapper that:
1. Automatically includes cookies (credentials: 'include').
2. Parses the canonical error envelope (`code`, `message`, `errors`, `request_id`, `details`).
3. Throws typed errors with the error code and field-level errors map.
4. Handles 401 (unauthorized) by redirecting to login.
5. Handles 429 (rate-limited) by showing retry-after information.

### Error Contract

All non-2xx responses from the backend follow the canonical envelope:

```json
{
  "code": "invalid_request",
  "message": "human-readable failure description",
  "errors": {},
  "request_id": "optional-correlation-id",
  "details": {}
}
```

The frontend should display `message` to the user and use `errors` for field-level validation
messages.

## Authentication Flow

1. User enters email on login page.
2. BFF POSTs to `/api/auth/otp/request` with email + Turnstile token.
3. Backend returns `{ ok, message, challenge_id }`.
4. Frontend stores `challenge_id` in component state and switches to "verify" step.
5. User enters 6-digit code.
6. BFF POSTs to `/api/auth/otp/verify` with `challenge_id` + code.
7. Backend sets HttpOnly session cookie via `Set-Cookie` (forwarded by BFF).
8. Frontend redirects to dashboard.

## Known Gaps

| Gap | Impact | Priority |
|-----|--------|----------|
| No mobile app | Web-only access | Medium |
| No offline-first support | Requires constant connection | Medium (ADR-0015 proposed) |
| No optimistic UI updates | Slower perceived performance | Low |
| No client-side caching strategy | Repeated API calls for same data | Low |
| No error boundary for API failures | Unhandled errors may crash UI | Medium |
| No loading skeletons | Blank states during data fetch | Low |

## Links

- `docs/adr/0006-bff-proxy-architecture.md` — BFF proxy architecture
- `docs/auth-flow.md` — Detailed OTP auth flow
- `docs/adr/0006-bff-proxy-architecture.md` — BFF proxy ADR
- `docs/architecture-overview.md` — Full system architecture (Section 8: Frontend folder tour)