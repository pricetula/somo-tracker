# API Deprecation Policy

## Purpose

Defines how Somotracker versions, deprecates, and removes API endpoints. Supports ADR-0024
(API Versioning, accepted).

## Versioning Model

Somotracker uses **URL-path versioning**: the API version is embedded in the URL path
(`/api/v1/*`). The current version is `v1`.

## Change Categories

### Backward-Compatible Changes (within v1)

These changes do **not** require a version bump and can be deployed at any time:

- Adding new endpoints
- Adding new optional request fields
- Adding new optional response fields
- Adding new enum values
- Adding new query parameters (optional)
- Fixing bugs that change error messages (not error codes)

### Breaking Changes (require v2)

These changes require a new API version (`v2`):

- Removing an endpoint
- Removing a request or response field
- Changing a field's type or format
- Changing an enum value's meaning
- Changing a URL path
- Changing an error code
- Making an optional field required

## Deprecation Process

When a breaking change is needed:

### Step 1: Design v2

1. Design the new endpoint(s) in `v2` under `/api/v2/*`.
2. Document changes in a new ADR.
3. Implement v2 endpoints alongside existing v1 endpoints.

### Step 2: Deprecate v1

1. Add a `Deprecation` response header to v1 endpoints:
   ```
   Deprecation: true
   Sunset: <RFC 1123 date, at least 6 months in the future>
   Link: </api/v2/{endpoint}>; rel="successor-version"
   ```
2. Log deprecation warnings when v1 endpoints are called.
3. Communicate deprecation to API consumers (frontend team, any external clients).

### Step 3: Deprecation Period (minimum 6 months)

- v1 endpoints remain fully functional.
- Frontend and clients are expected to migrate to v2.
- Monitor v1 usage to identify stragglers.

### Step 4: Remove v1

1. After the sunset date, remove v1 endpoints.
2. Return 410 Gone for any remaining v1 calls.
3. Remove v1 code from the backend.

## Frontend Versioning

The Next.js BFF (ADR-0006) proxies frontend routes to backend versions independently:

- Frontend routes under `frontend/src/app/api/` proxy to `/api/v1/*` by default.
- When backend moves to `v2`, update BFF proxy routes to point to `/api/v2/*`.
- Frontend and backend can be versioned on different schedules.

## Current State

All current endpoints are `v1`. No deprecation headers are currently emitted. No v2 endpoints
exist. This policy takes effect when the first breaking change is planned.

## Communication

Deprecation announcements are made via:
1. API response headers (`Deprecation`, `Sunset`, `Link`).
2. `docs/changelog.md` (to be created).
3. Direct communication to the frontend team (since the frontend is the primary API consumer).

## Links

- `docs/adr/0024-api-versioning.md` — API versioning ADR (accepted)
- `docs/adr/0006-bff-proxy-architecture.md` — BFF proxy ADR
- `docs/deployment.md` — Production deployment overview