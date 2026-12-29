# ADR-0043: Remove dead navigation links and placeholder UI

## Metadata

| Field      | Value                          |
| ---------- | ------------------------------ |
| id         | ADR-0043                       |
| title      | Remove dead navigation links and placeholder UI |
| status     | proposed                       |
| date       | 2026-01-01                     |
| author     | frontend                       |
| deciders   | frontend                       |
| relates_to | ADR-0042                       |

## Status

proposed

## Context

`components/shared/app-sidebar/app-sidebar.tsx:27-113` defines `navGroups` with 12 groups, but only about half the links resolve to actual pages. Dead links include:

- `/exams`, `/grades` (Assessment group)
- `/attendance`, `/timetable`, `/events` (Operations group)
- `/fees` (Finance group)
- `/library/books`, `/library/members`, `/library/loans` (Library group)
- `/transport/routes`, `/transport/vehicles` (Transport group)
- `/hostel/rooms`, `/hostel/allocations` (Hostel group)

Clicking these produces 404s or falls through to catch-all routes, eroding trust in the navigation.

Additional placeholder UI:

- `components/shared/authorized-layout/authorized-layout.tsx:21` — `<div>breadcrumb</div>` literal placeholder instead of a real breadcrumb component.
- `features/subjects/components/subjects-table.tsx:51,54,57` — `<Button onClick={() => {}}>` ×3 (View / Edit / Toggle Active) with empty handlers.
- `app/(authorized)/ui/page.tsx` — 211-line component playground ("Public page to verify shadcn component setup"), not product UI.

## Decision

1. **Remove navigation entries with no corresponding route** from `navGroups` in `app-sidebar.tsx`. Keep only groups/links that map to existing pages (`/`, `/students`, `/teachers`, `/admins`, `/owners`, `/guardians`, `/invites`, `/classes`, `/subjects`, `/academic-years`, `/terms`, `/schools`, `/settings`). If a route is planned but not built, do not add it to the nav until the page exists.

2. **Replace the breadcrumb placeholder** in `authorized-layout.tsx` with either a real breadcrumb component or remove it entirely.

3. **Remove or wire the no-op subject buttons** in `subjects-table.tsx` — either connect them to real actions or delete them.

4. **Decide on `app/(authorized)/ui/page.tsx`** — either remove it (it is not product UI) or gate it behind a dev/feature flag so it does not ship to users.

## Alternatives Considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| Keep dead links with "coming soon" disabled state | Nav structure preserved | Disabled links still look clickable; misleading | Rejected |
| Keep dead links, add routes later | No nav churn now | Broken links ship to users | Rejected |
| Remove dead links outright | Clean nav, no 404s | Features must be added to nav when their pages are built | Accepted |
| Keep `ui/page.tsx` as public showcase | Handy for QA | Not product code; ships to authorized users | Rejected — remove or flag as dev-only |

## Consequences

### Positive

- Navigation only links to working pages.
- No placeholder text or empty buttons in production UI.
- Smaller codebase; less surface area to maintain.

### Negative

- Sidebar appears less "complete" until missing modules are built (but broken links are worse).

### Neutral / Risks

- When future modules (attendance, fees, etc.) are built, someone must remember to add them to `navGroups`.

## Links

- `components/shared/app-sidebar/app-sidebar.tsx` — navGroups to prune
- `components/shared/authorized-layout/authorized-layout.tsx` — breadcrumb placeholder
- `features/subjects/components/subjects-table.tsx` — no-op buttons
- `app/(authorized)/ui/page.tsx` — component playground
- ADR-0042 — sidebar decomposition
