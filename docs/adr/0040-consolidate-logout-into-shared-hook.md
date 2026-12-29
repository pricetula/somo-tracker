# ADR-0040: Consolidate logout into a shared hook

## Metadata

| Field      | Value                          |
| ---------- | ------------------------------ |
| id         | ADR-0040                       |
| title      | Consolidate logout into a shared hook |
| status     | proposed                       |
| date       | 2026-01-01                     |
| author     | frontend                       |
| deciders   | frontend                       |
| relates_to | ADR-0037                       |

## Status

proposed

## Context

Logout side effects are duplicated across three components:

1. `components/logout-button.tsx` — `fetch('/api/auth/logout', ...)` then `router.push('/login')`.
2. `components/shared/app-sidebar/nav-user.tsx:123` — identical inline `handleLogout` (fetch + redirect).
3. `components/session-guard.tsx` — intercepts 401, calls logout via `originalFetch`, clears cookies, full-page redirect.

The same three-step sequence (POST logout, clear client cookies, navigate to /login) is implemented independently in each place. If the logout endpoint or redirect path changes, all three must be updated. The `SessionGuard` also intercepts every `window.fetch` call globally, which is heavy-handed and couples session handling to the network layer.

## Decision

Extract a single `useLogout()` hook in `features/auth/hooks/use-logout.ts`:

```ts
export function useLogout() {
  const router = useRouter();
  const mutation = useMutation({
    mutationFn: () => fetch("/api/auth/logout", {
      method: "POST",
      credentials: "include",
    }),
    onSuccess: () => router.push("/login"),
    onError: () => router.push("/login"), // redirect anyway
  });

  return {
    logout: mutation.mutateAsync,
    isPending: mutation.isPending,
    error: mutation.error,
  };
}
```

Then:

- `LogoutButton` uses `useLogout()`.
- `NavUser` uses `useLogout()` for its menu item.
- `SessionGuard` keeps its 401 interception but delegates the actual logout call to the same hook logic (or a shared `performLogout()` helper) instead of inline `fetch` + redirect.

The cookie-clearing (`document.cookie = ...`) and full-page reload are session-termination concerns and stay in `SessionGuard` (or a dedicated `signOut()` utility), but the POST+redirect is centralized.

## Alternatives Considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| Keep three copies, add a comment | No refactor | Inconsistent if endpoint changes | Rejected |
| Centralize in `SessionGuard` only, import it everywhere | Single place | Couples UI components to a guard that renders `null`; odd dependency | Rejected |
| Extract `useLogout()` hook + shared `signOut()` utility | Clean separation; UI uses hook, guard uses utility | Two small files instead of one | Accepted |

## Consequences

### Positive

- Logout behavior defined once; bug fixes apply everywhere.
- `LogoutButton` and `NavUser` become thinner.
- Easier to test logout flow in isolation.

### Negative

- `SessionGuard` still needs its own interception logic (it runs outside React's component lifecycle); the shared utility must be importable outside components.

### Neutral / Risks

- Must ensure `router.push('/login')` after logout works identically in all callers (currently it does).

## Links

- `components/logout-button.tsx`
- `components/shared/app-sidebar/nav-user.tsx`
- `components/session-guard.tsx`
- `features/auth/hooks/use-logout.ts` — new file to create
