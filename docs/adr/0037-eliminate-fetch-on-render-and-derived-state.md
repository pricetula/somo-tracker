# ADR-0037: Eliminate fetch-on-render and derived state

## Metadata

| Field      | Value                          |
| ---------- | ------------------------------ |
| id         | ADR-0037                       |
| title      | Eliminate fetch-on-render and derived state |
| status     | proposed                       |
| date       | 2026-01-01                     |
| author     | frontend                       |
| deciders   | frontend                       |
| relates_to | ADR-0038, ADR-0044             |

## Status

proposed

## Context

React Query state is being duplicated into local `useState` and triggered imperatively inside `useEffect`, breaking React's render-as-you-fetch model and causing redundant renders:

- `app/(authorized)/invites/accept/invites-accept-client.tsx:13-35` — a local `error`/`setError` useState mirrors `acceptInvite.error` that already exists on the mutation. `mutateAsync` is called imperatively inside a `useEffect` keyed on `token`, `isPending`, and `mutateAsync` itself — a fetch-on-render side effect that re-runs whenever any dependency changes.
- `components/shared/data-table/components/data-table.tsx:143-173` — three `useEffect`s keyed on `deleteMutation.isSuccess` / `isError` fire toasts and close the dialog. Mutation-outcome side effects belong in `useMutation` callbacks, not render effects.
- `components/shared/app-sidebar/school-switcher.tsx` and `components/shared/app-sidebar/nav-user.tsx` — duplicate logout fetch logic inline instead of a shared mutation.

This pattern makes data flow harder to trace: the same value lives in both the query cache and local state, and effects can run after commit, causing flash-of-wrong-state and extra re-renders.

## Decision

Drive all UI exclusively from Tanstack Query mutation/query state; delete duplicated local state and effect-driven side effects:

1. **Invites accept page** — Remove `error`/`setError` and the `useEffect`. Render from `acceptInvite.isPending`, `acceptInvite.error`, and `acceptInvite.mutateAsync`. Place the redirect + toast in `onSuccess`/`onError` callbacks (or `onSettled`) on the mutation hook, not in an effect.
2. **Data table deletion** — Move toast display and dialog-close logic into `deleteMutation`'s `onSuccess`/`onError`/`onSettled` callbacks. Delete the three `useEffect`s that key on `isSuccess`/`isError`.
3. **General rule** — If a value is already derivable from a Query or Mutation (`data`, `error`, `isPending`, `isSuccess`, `isError`), do not copy it into `useState`. If an action should fire on settlement, use the mutation lifecycle callbacks.

## Alternatives Considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| Keep local state + effect, add `useSyncExternalStore` | Reads from cache directly | Still duplicates state; more complex | Rejected |
| Keep effects, add guards to prevent re-runs | Minimal change | Effects still run after commit; logic scattered | Rejected |
| Move all side effects to mutation callbacks | Single source of truth, no render-phase surprises | Requires moving logic from components into hooks | Accepted |

## Consequences

### Positive

- One source of truth for asynchronous state (the Query/Mutation itself).
- No flash of local error state that differs from query error.
- Fewer `useEffect` dependency arrays to maintain.
- Toasts and redirects fire predictably on settlement.

### Negative

- Components must pass callbacks (`onSuccess`, `onError`) into hooks or configure them at hook definition time.
- Slightly more logic moves from UI components into data hooks.

### Neutral / Risks

- Existing tests may assert on `useState`-driven error UI; they will need updating to assert on mutation state.

## Links

- `app/(authorized)/invites/accept/invites-accept-client.tsx` — primary example
- `components/shared/data-table/components/data-table.tsx` — mutation effect examples
- ADR-0038 — query factory standardization
