# ADR-0039: Fix DataTable query-key cache fragmentation

## Metadata

| Field      | Value                          |
| ---------- | ------------------------------ |
| id         | ADR-0039                       |
| title      | Fix DataTable query-key cache fragmentation |
| status     | proposed                       |
| date       | 2026-01-01                     |
| author     | frontend                       |
| deciders   | frontend                       |
| relates_to | ADR-0027, ADR-0038             |

## Status

proposed

## Context

`components/shared/data-table/hooks/use-data-table.ts:46-53` builds the TanStack Query key by appending serialized sorting, filters, and search:

```ts
queryKey: [
  ...queryKey,
  "list",
  JSON.stringify(sorting),
  JSON.stringify(filters),
  JSON.stringify(search),
],
```

Problems:

- `queryKey` (e.g. `adminKeys.list()` → `["admins","list"]`) already contains `"list"`; the code appends another literal `"list"`, producing `["admins","list","list",...]`.
- Every sort/filter/search change produces a brand-new cache entry, fragmentating the cache. Switching sort order creates a new entry instead of reusing the same resource list.
- The key includes `JSON.stringify(...)` of objects whose key order may vary, producing different strings for semantically identical filter state.
- Stale entries are never efficiently reclaimed because they are keyed by transient UI state.

## Decision

Remove sorting, filters, and search from the query key entirely. They belong only in `queryFn` parameters:

```ts
// Before (fragmented)
queryKey: [...queryKey, "list", JSON.stringify(sorting), JSON.stringify(filters), JSON.stringify(search)],

// After (stable)
queryKey: [...queryKey, "list"],
```

Sorting, filters, and search are passed to `fetchPage` via `queryFn` as before. Because `queryFn` closes over the current values, each refetch uses the right parameters without polluting the cache key.

If a future requirement demands caching per filter-set, introduce an explicit named key variant (e.g. `...queryKey, "list:filtered"`) rather than serializing arbitrary UI state into the key.

## Alternatives Considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| Keep serialized state in key | Cache isolates each filter state | Fragmentation, duplicate fetches, cache bloat | Rejected |
| Hash the serialized state into one suffix | Slightly less fragmentation | Still creates many keys; hash collisions possible | Rejected |
| Remove state from key, pass via queryFn only | Stable key, cache hits across sort/filter changes | Must ensure queryFn closes over current values | Accepted |

## Consequences

### Positive

- One cache entry per resource list instead of one per UI state permutation.
- Sorting/filtering changes refetch against the same key, leveraging `staleTime` correctly.
- Simpler `invalidateQueries({ queryKey: [...] })` calls that actually match.

### Negative

- All filter/sort variants share one entry; if `staleTime` is long, a stale filter result may show briefly after a change. Mitigated by `staleTime: 0` or short `staleTime` on table queries (already the case at 5 min, but could be lower).

### Neutral / Risks

- `gcTime` (5 min) now governs the whole list rather than per-filter entries; acceptable.

## Links

- `components/shared/data-table/hooks/use-data-table.ts:46-53` — code to change
- ADR-0027 — DataTable architecture
- ADR-0038 — query factory standardization
