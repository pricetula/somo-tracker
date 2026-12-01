# ADR-0028: School ID Resolved from Session, Not Frontend

## Metadata

| Field | Value |
|-------|-------|
| id | ADR-0028 |
| title | School ID Resolved from Session, Not Frontend |
| status | proposed |
| date | 2026-12-01 |
| author | engineering |
| deciders | backend, frontend, security |
| relates_to | ADR-0003, ADR-0008, ADR-0019 |

## Status

proposed

## Context

The school configuration feature (schools list, grading bands, subjects, academic years/terms) was implemented in PR #227 (merged) and PR #228 (open). Both pass `schoolId` from the frontend route params to the backend:

- Frontend API calls use URL paths like `/api/education/schools/${schoolId}/grading-bands`
- Backend handlers parse `schoolID` from `c.Params("id")` and trust it
- Frontend hooks and editors accept `schoolId` as a parameter

The session resolver (`backend/internal/platform/middleware/session_resolver.go`) already attaches `userID`, `organizationID`, and `activeSchoolID` to `c.Locals` on every authenticated request. These are the authoritative values for the current user's context.

Allowing the frontend to supply `schoolId` means a malicious or compromised frontend could manipulate resources belonging to a different school, bypassing session-scoped authorization.

## Decision

Adopt the rule that **`userID`, `organizationID`, and `schoolID` must be resolved from the session in the backend, never accepted from the frontend for normal CRUD**:

1. **Non-list school endpoints** (get/update school, grading bands, subjects, academic years/terms): Backend reads `schoolID` from `c.Locals("activeSchoolID")`. Frontend does not send it.
2. **List schools endpoint**: Backend reads `userID` from `c.Locals("userID")` and returns schools belonging to that user. No school ID input needed — this is the school selection step.
3. **School switching exception**: If a user wants to configure a different school, that is a separate explicit action (e.g. `POST /api/v1/schools/switch`) that updates the session's `activeSchoolID`. Only after a successful switch does the new school ID become authoritative.

### Consequences

#### Positive

- Frontend cannot manipulate resources belonging to another school by tampering with route params or request bodies.
- Single source of truth for school context: the session.
- Consistent with existing `userID`/`organizationID` resolution pattern.

#### Negative

- Requires refactoring school configuration handlers to read `activeSchoolID` from context instead of URL params.
- Requires refactoring frontend API calls and hooks to remove `schoolId` parameters.
- Requires adding a school-switching endpoint if one does not exist.

### Neutral / Risks

- PR #227 (merged into develop) and PR #228 (open) both violate this rule and must be fixed in a follow-up branch.
- Frontend route `/schools/[schoolId]` still uses `schoolId` for navigation/display but must not send it to the API for mutations.
- `activeSchoolID` may be null for some sessions; handlers must return 400/404 when no active school is set and one is required.

## Links

- Session management: `docs/adr/0003-session-management.md`
- Per-school configuration: `docs/adr/0008-per-school-configuration-overrides.md`
- RBAC authorization: `docs/adr/0019-rbac-authorization.md`
- Session resolver: `backend/internal/platform/middleware/session_resolver.go`
- School handlers: `backend/internal/education/handler/handler.go`
- School API: `frontend/src/features/schools/api/schools.api.ts`
- School hooks: `frontend/src/features/schools/hooks/use-schools.ts`
- Related PRs: #227 (merged), #228 (open)
