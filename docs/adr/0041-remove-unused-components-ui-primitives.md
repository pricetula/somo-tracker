# ADR-0041: Remove unused components/ui primitives

## Metadata

| Field      | Value                          |
| ---------- | ------------------------------ |
| id         | ADR-0041                       |
| title      | Remove unused components/ui primitives |
| status     | proposed                       |
| date       | 2026-01-01                     |
| author     | frontend                       |
| deciders   | frontend                       |
| relates_to | ADR-0036                       |

## Status

proposed

## Context

A grep across `frontend/src` shows these `components/ui/` files have **zero imports** anywhere in the codebase:

| File | Approx. size | Notes |
|------|-------------|-------|
| `components/ui/breadcrumb.tsx` | ~small | 0 imports |
| `components/ui/calendar.tsx` | 221 lines | 0 imports; substantial dead code |
| `components/ui/scroll-area.tsx` | ~small | 0 imports |
| `components/ui/switch.tsx` | ~small | 0 imports |
| `components/ui/table.tsx` | ~small | 0 imports; ironic — the custom div-grid (ADR-0036) reimplements a table badly |

`calendar.tsx` imports `react-day-picker` and defines a full `Calendar` + `CalendarDayButton` with ~20 class-name slots — dead weight and an unused dependency surface.

## Decision

Delete the five unused files:

1. `components/ui/breadcrumb.tsx`
2. `components/ui/calendar.tsx`
3. `components/ui/scroll-area.tsx`
4. `components/ui/switch.tsx`
5. `components/ui/table.tsx`

If `table.tsx` is later needed for non-virtualized tables, restore it from git and adopt it per ADR-0036 rather than continuing with the div-grid. Do not keep dead code "in case it might be useful."

Run `pnpm typecheck` and the pre-push checks after deletion to confirm nothing references them.

## Alternatives Considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| Keep files as "future use" | No immediate work | Dead code accumulates; lint/import checks may flag | Rejected |
| Move to a `components/ui/deprecated/` folder | Preserves code | Still ships dead code; unclear ownership | Rejected |
| Delete outright | Clean slate, no maintenance burden | Need to restore from git if needed later | Accepted |

## Consequences

### Positive

- Smaller bundle (calendar removes `react-day-picker` import surface).
- Fewer files to audit during future UI reviews.
- Clearer signal about which primitives are actually in use.

### Negative

- If a feature genuinely needs a calendar or breadcrumb, it must be re-created (trivial from git history).

### Neutral / Risks

- `table.tsx` deletion removes the semantic table option; pair this ADR with ADR-0036 so the table is either adopted or intentionally removed.

## Links

- `components/ui/table.tsx` — existing unused semantic table primitive
- ADR-0036 — semantic HTML / table migration
