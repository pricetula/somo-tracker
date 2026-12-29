# ADR-0042: Decompose the god Sidebar component

## Metadata

| Field      | Value                          |
| ---------- | ------------------------------ |
| id         | ADR-0042                       |
| title      | Decompose the god Sidebar component |
| status     | proposed                       |
| date       | 2026-01-01                     |
| author     | frontend                       |
| deciders   | frontend                       |
| relates_to | ADR-0036                       |

## Status

proposed

## Context

`components/ui/sidebar.tsx` is 729 lines — the largest file in `components/ui`. It is a full port of the shadcn sidebar containing:

- `SidebarProvider` + React context + `useSidebar()`
- Cookie persistence (`sidebar_state`, 7-day max-age)
- `Cmd+B` / `Ctrl+B` keyboard shortcut listener
- Mobile `Sheet` variant
- `useRender` / `mergeProps` machinery (~20 sub-components: groups, items, buttons, sub-items, badges, skeletons, separators, inputs, headers, footers)
- 26 inline lucide icon imports
- `SidebarMenuSkeleton` uses `Math.random()` for skeleton width (non-deterministic)

`components/shared/app-sidebar/app-sidebar.tsx` then hard-codes a 12-group navigation with links to routes that do not exist (`/exams`, `/grades`, `/attendance`, `/timetable`, `/events`, `/fees`, `/library/*`, `/transport/*`, `/hostel/*`).

The component is over-engineered for a school-management shell and mixes infrastructure (cookies, keyboard shortcuts, context) with presentation.

## Decision

Determine which sidebar features are actually used (expanded/collapsed toggle + mobile sheet are likely the only ones needed), then decompose:

1. **Split `sidebar.tsx` into focused files:**
   - `components/ui/sidebar.tsx` — `Sidebar`, `SidebarContent`, `SidebarInset`, `SidebarTrigger`, `SidebarRail` (presentation only)
   - `components/ui/sidebar-provider.tsx` — `SidebarProvider`, context, `useSidebar()` (state only)
   - Drop `useRender`/`mergeProps`, cookie persistence, keyboard shortcut, and the 20+ sub-components unless a consumer is found.

2. **Remove dead navigation links** (see ADR-0043) so `NavMain` only renders routes that exist.

3. **Remove `SidebarMenuSkeleton`'s `Math.random()`** — use a fixed width or remove the skeleton variant.

If cookie state or the keyboard shortcut are proven necessary, re-add them as small, standalone utilities rather than baking them into the 729-line component.

## Alternatives Considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| Keep as-is, add JSDoc | No refactor | 729-line god component persists; dead code (cookies, shortcuts, 26 icons) | Rejected |
| Replace with a third-party sidebar library | Offloads maintenance | New dependency; still pays for unused features | Rejected |
| Split into presentation + state files | Clear boundaries, smaller files | Slightly more files to navigate | Accepted |

## Consequences

### Positive

- Each file has a single responsibility.
- Easier to tree-shake unused sidebar features.
- Less cognitive load when modifying sidebar layout.
- Removes non-deterministic `Math.random()` skeleton width.

### Negative

- Consumers importing from `@/components/ui/sidebar` may need updated import paths if sub-components move.
- Any feature relying on `useSidebar()` context must import from the provider file.

### Neutral / Risks

- Cookie-based sidebar persistence is client-only; if removed, sidebar state resets on refresh (acceptable for a collapsible nav).

## Links

- `components/ui/sidebar.tsx` — 729-line god component to decompose
- `components/shared/app-sidebar/app-sidebar.tsx` — consumer with dead nav links
- ADR-0043 — dead navigation link removal
