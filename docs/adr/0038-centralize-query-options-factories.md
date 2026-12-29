# ADR-0038: Centralize TanStack Query options factories

## Metadata

| Field      | Value                          |
| ---------- | ------------------------------ |
| id         | ADR-0038                       |
| title      | Centralize TanStack Query options factories |
| status     | proposed                       |
| date       | 2026-01-01                     |
| author     | frontend                       |
| deciders   | frontend                       |
| relates_to | ADR-0037, ADR-0039             |

## Status

proposed

## Context

Every feature hook re-defines `queryKey` and `queryFn` inline inside `useQuery(...)`. Examples:

- `features/admins/hooks/use-admins.ts:7-10`
- `features/teachers/hooks/use-teachers.ts:13-17`
- `features/classes/hooks/use-classes.ts:15,44,70`
- `features/attendance/hooks/use-attendance.ts:20-22` — `queryKey: [...attendanceKeys.list(), params]`
- `features/assessments/hooks/use-assessments.ts:24-25` — `queryKey: [...assessmentKeys.list(), params]`
- `features/subjects/hooks/use-subjects.ts:17-18`

Consequences:

- Query configuration is scattered across 15+ hook files instead of living next to the API client functions.
- `queryKey` arrays cannot be reused reliably by `invalidateQueries` because they are constructed ad hoc at call sites.
- `queryFn` closures duplicate parameter marshalling (cursor, limit, sorting, filters) in every hook.
- No single place to set `staleTime`, `gcTime`, `retry`, or `enabled` per resource.

## Decision

Introduce `queryOptions(...)` factories per resource, defined alongside the existing `*Keys` objects (e.g. in `api/*.keys.ts` or a new `api/*.queries.ts` file). Hooks become thin wrappers:

```ts
// Before
export function useAdmins() {
  return useQuery({
    queryKey: adminKeys.list(),
    queryFn: () => listAdmins({...}),
    staleTime: 5 * 60 * 1000,
  });
}

// After
export function useAdmins() {
  return useQuery(adminOptions.list());
}
```

Factories return the full options object (`queryKey`, `queryFn`, `staleTime`, `enabled`, etc.), so call sites, `invalidateQueries`, and `cancelQueries` all reference the same canonical key shape.

For parameterized queries (attendance, assessments, subjects), the factory accepts parameters and returns a stable key + queryFn closure:

```ts
export function attendanceOptions(params) {
  return {
    queryKey: [...attendanceKeys.list(), params],
    queryFn: () => listAttendance(params),
    staleTime: 5 * 60 * 1000,
  };
}
```

## Alternatives Considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| Keep inline `useQuery` in every hook | No new files | Config duplicated 15+ times; keys hard to reuse | Rejected |
| Centralize all queries in one `queries.ts` file | Single location | Couples unrelated resources; large file | Rejected |
| Factory per resource next to its keys file | Colocated with API, easy to find | Slightly more files | Accepted |

## Consequences

### Positive

- One canonical `queryKey` per resource, usable by both `useQuery` and `invalidateQueries`.
- `queryFn` and parameter marshalling live in one place.
- Hooks become one-liners, easier to read and review.
- Global defaults (`staleTime`, `gcTime`) can be changed in one factory instead of 15 hooks.

### Negative

- New abstraction layer; developers must learn the factory convention.
- Initial migration touches every feature hook.

### Neutral / Risks

- Factories must not capture unstable closures that cause unnecessary re-subscriptions.
- `enabled: !!id` patterns must be preserved in factories for detail queries.

## Links

- `features/*/api/*.keys.ts` — existing key factories to extend
- `features/*/hooks/*.ts` — all hook call sites to refactor
- ADR-0039 — related query-key cache concern
