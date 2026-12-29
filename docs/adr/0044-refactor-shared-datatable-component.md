# ADR-0044: Refactor Shared DataTable Component

## Metadata

| Field      | Value                                 |
| ---------- | ------------------------------------- |
| id         | ADR-0044                              |
| title      | Refactor Shared DataTable Component   |
| status     | proposed                              |
| date       | 2026-01-01                            |
| author     | frontend                              |
| deciders   | frontend                              |
| relates_to | ADR-0027, ADR-0036, ADR-0037, ADR-0038, ADR-0039 |

## Status

proposed

## Context

The shared DataTable component (`components/shared/data-table/`) is a reusable, server-driven table abstraction used across many resource pages (students, teachers, classes, guardians, subjects, invites, owners, admins, schools). It owns data fetching, pagination, virtualization, selection, filtering, sorting, and bulk deletion.

Current implementation has several issues identified during audit:

### 1. Non-semantic table markup (a11y)

**Files:** `components/shared/data-table/components/data-table-body.tsx`, `data-table-header.tsx`

Rows are rendered as `<div role="row">` with `onClick={handleRowClick}`, cells as `<div role="cell">`, and column headers as `<div role="columnheader" onClick>`. The row `div` is not keyboard-focusable and has no Enter/Space activation handler, so row navigation is mouse-only. Column header sorting is likewise mouse-only.

The semantic shadcn `<table>` primitive (`components/ui/table.tsx`) exists but has zero imports in the codebase. The custom div-grid reimplements a table without native table semantics.

### 2. Query-key cache fragmentation

**File:** `components/shared/data-table/hooks/use-data-table.ts:46-53`

```ts
queryKey: [
  ...queryKey,
  "list",
  JSON.stringify(sorting),
  JSON.stringify(filters),
  JSON.stringify(search),
],
```

Every sort/filter/search change produces a brand-new cache entry because serialized UI state is embedded in the query key. The base `queryKey` (e.g. `adminKeys.list()` → `["admins","list"]`) already contains `"list"`; the code appends another literal `"list"`, producing `["admins","list","list",...]`. Cache fragmentation causes repeated refetches and stale entries that are never efficiently reclaimed.

### 3. Mutation outcome side effects in `useEffect`

**File:** `components/shared/data-table/components/data-table.tsx:143-173`

Three `useEffect`s keyed on `deleteMutation.isSuccess` / `isError` fire toasts and close the confirmation dialog:

- Effect 1: shows "Deleted" / "Some deletions failed" toast on `isSuccess`
- Effect 2: shows "Deletion failed" toast on `isError`
- Effect 3: closes the delete dialog and clears `deleteIds` on `isSuccess`

These mutation-outcome side effects belong in `useMutation`'s `onSuccess`/`onError`/`onSettled` callbacks, not in render-phase effects. Effects keyed on mutation status can run after commit, causing flash-of-wrong-state and extra re-renders.

### 4. Inline `queryKey`/`queryFn` without `queryOptions` factories

**File:** `components/shared/data-table/hooks/use-data-table.ts:44-53`

The `useInfiniteQuery` call defines `queryKey` and `queryFn` inline inside the hook. No shared `queryOptions(...)` factory exists for DataTable queries, so key construction and parameter marshalling cannot be reused by `invalidateQueries` or `cancelQueries` callers reliably.

### 5. Loading state / CLS

**File:** `components/shared/data-table/components/data-table-body.tsx:177-221`

Skeleton rows render inside `DataTableBody` during initial load and load-more. The skeleton block mirrors the real row grid exactly (same `gridTemplateColumns`, borders, padding, sticky columns). This is generally correct per ADR-0027 section 2.3, but the virtualized path renders skeletons absolutely positioned inside a relative container, while the non-virtualized path appends them below data rows. Both paths should preserve layout stability so the outer container does not shift.

### 6. Local selection state

**File:** `components/shared/data-table/hooks/use-data-table.ts:23-28`

`selectedIds` and `selectAllMode` are local `useState`. This is acceptable for selection (it is client UI state, not server state), but the "select all across pages" effect (lines ~111-129) mutates `selectedIds` inside `useEffect` when `selectAllMode` is true and new pages load. This effect-driven setState should be reviewed for necessity and simplified.

## Decision

Refactor the shared DataTable to:

1. **Make rows and headers keyboard-operable.** Convert `<div role="row" onClick>` to a focusable `<button role="row" tabIndex={0}>` with `onKeyDown` handling Enter and Space. Convert column header `<div role="columnheader" onClick>` to `<button role="columnheader" tabIndex={0}>` with Enter/Space sort activation. Keep the grid layout for virtualization compatibility. Do not switch to semantic `<table>` unless virtualization is dropped for a given table.

2. **Remove sorting/filter/search from query key.** The query key becomes `[...queryKey, "list"]` only. Sorting, filters, and search are passed solely through `queryFn` parameters. This stabilizes the cache so sort/filter changes refetch against the same key instead of creating fragmented entries.

3. **Move mutation side effects to lifecycle callbacks.** Move toast display and delete-dialog close logic from the three `useEffect`s in `data-table.tsx` into `deleteMutation`'s `onSuccess`/`onError`/`onSettled` callbacks. Delete the effects.

4. **Add `queryOptions(...)` factory for DataTable.** Create a factory that returns the canonical `queryKey` and `queryFn` for DataTable queries, usable by both `useInfiniteQuery` and `invalidateQueries`/`cancelQueries`. The factory accepts `queryKey`, `fetchPage`, `pageSize`, sorting, filters, search as inputs.

5. **Preserve loading-state layout stability.** Ensure skeleton rows match the real row grid exactly (same `gridTemplateColumns`, cell borders, padding, sticky columns) in both virtualized and non-virtualized paths. Skeletons must not replace the outer semantic container or cause layout shift.

6. **Review select-all effect.** Evaluate whether the `useEffect` that adds newly loaded rows to selection in select-all mode can be simplified or moved to a callback.

## Constraints (must not break)

The following existing behaviors are in production and must continue to work unchanged:

### Virtualization (TanStack Virtual)

- Rows are positioned absolutely via `useVirtualizer` with `top`, `left`, `right`, `height` styles (see `data-table-body.tsx` virtualized path, lines ~195-210).
- The virtualizer measures `count` (totalRowCount), `getScrollElement` (scrollRef), and `estimateSize` (44px when enabled).
- Converting row `<div>` to `<button>` must **not** change positioning: absolutely positioned rows must keep `top`, `left`, `right`, `height` styles and the same CSS class names that drive grid layout.
- The scroll container (`scrollRef`) with `overflow-auto`, `min-h-0`, `maxHeight: calc(100dvh - 16rem)` must remain the scroll element.
- Virtual item count, overscan (10), and measure behavior must remain unchanged.

### Horizontal scroll

- Rows use `gridTemplateColumns` from `columnWidths` (built from column `meta.width`/`meta.minWidth`, defaulting to `minmax(100px, 1fr)`).
- Each row has `minWidth: "max-content"` and `width: "100%"` to allow horizontal overflow scrolling.
- Cells use `border-r border-border` and `px-4 py-3` padding; sticky selection/actions columns use `left-0`/`right-0` with `z-20`.
- Converting row `<div>` to `<button>` must **not** change `gridTemplateColumns`, `minWidth`, `width`, cell padding, cell borders, or sticky column positioning.
- Horizontal scroll must continue to work for tables with wide columns (e.g. schools with `meta: { width: "250px" }`).

### Scroll container

- The outer scroll div (`ref={scrollRef}`, className `flex-1 overflow-auto min-h-0 border border-border rounded-md`, style `maxHeight: "calc(100dvh - 16rem)"`) must remain unchanged.
- `DataTableToolbar` and `DataTableHeader` must remain visible during loading (per ADR-0027 section 2.3).

## Implementation details

### File: `components/shared/data-table/hooks/use-data-table.ts`

**Current query-key construction (line 46-53):**

```ts
queryKey: [
  ...queryKey,
  "list",
  JSON.stringify(sorting),
  JSON.stringify(filters),
  JSON.stringify(search),
],
```

**Change:** Replace with stable key:

```ts
queryKey: [...queryKey, "list"],
```

Sorting, filters, and search remain in `queryFn` params (already done at line 53-55). No change to `queryFn` needed.

**New: `dataTableQueryOptions` factory.** Add an exported function (in this hook file or a new `queries.ts` file alongside) that returns a `UseInfiniteQueryOptions` object:

```ts
export function dataTableQueryOptions<T>({
  queryKey,
  fetchPage,
  pageSize,
  sorting,
  filters,
  search,
}: {
  queryKey: QueryKey;
  fetchPage: (params: { cursor: string | null; limit: number; sorting: SortingState; filters: Record<string, string | string[]>; search: string }) => Promise<DataTablePage<T>>;
  pageSize?: number;
  sorting: SortingState;
  filters: Record<string, string | string[]>;
  search: string;
}) {
  return {
    queryKey: [...queryKey, "list"],
    queryFn: ({ pageParam = null }) =>
      fetchPage({
        cursor: pageParam as string | null,
        limit: pageSize ?? 50,
        sorting,
        filters,
        search,
      }),
    getNextPageParam: (lastPage: DataTablePage<T>) =>
      lastPage.hasMore && lastPage.nextCursor ? lastPage.nextCursor : undefined,
    initialPageParam: null,
  };
}
```

Callers pass the same arguments; the hook becomes a thin wrapper around `useInfiniteQuery(dataTableQueryOptions({...}))`.

**Select-all effect (lines ~111-129):** Review the effect that adds newly loaded rows to `selectedIds` when `selectAllMode` is true. Determine if it can be replaced with a callback invoked when pages load, or kept as an effect with a clearer dependency array.

### File: `components/shared/data-table/components/data-table-body.tsx`

**Row element (line 89):**

Current:
```tsx
<div
  key={rowId}
  role="row"
  className="grid border-b border-border ..."
  style={{...}}
  data-selected={checked}
  onClick={handleRowClick}
>
```

**Change:** Convert to keyboard-operable row button:

```tsx
<button
  key={rowId}
  role="row"
  tabIndex={0}
  className="grid border-b border-border ..."
  style={{...}}
  data-selected={checked}
  onClick={handleRowClick}
  onKeyDown={(e) => {
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      handleRowClick(e as React.MouseEvent);
    }
  }}
>
```

**Cell elements (lines 102-123):** Keep `<div role="cell">` for presentation cells. Ensure checkbox cell stops propagation on click so row navigation doesn't fire when selecting (already handled at line 107-109).

**Row actions cell:** Keep `<div role="cell">` containing the `DropdownMenu`. Ensure clicking the menu trigger does not bubble to the row button (the `DropdownMenuTrigger` should call `e.stopPropagation()`).

**Skeleton rows (lines 177-221):** Preserve exact grid match with real rows:
- Same `gridTemplateColumns` from `totalWidths()`
- Same cell padding (`px-4 py-3`)
- Same cell borders (`border-r border-border`)
- Same row border (`border-b border-border`)
- Same sticky selection column (with `<Skeleton>` instead of `<Checkbox>`)
- Same sticky actions column (with `<Skeleton>` instead of dropdown)

No outer container replacement. Skeletons render inside the same container as real rows.

### File: `components/shared/data-table/components/data-table-header.tsx`

**Column header element (line 76):**

Current:
```tsx
<div
  key={id}
  role="columnheader"
  className="px-4 py-3 flex items-center gap-2 cursor-default select-none group border-r border-border"
  onClick={() => handleSort(id)}
  aria-sort={...}
>
```

**Change:** Convert to keyboard-operable header button:

```tsx
<button
  key={id}
  role="columnheader"
  tabIndex={0}
  className="px-4 py-3 flex items-center gap-2 group border-r border-border"
  onClick={() => handleSort(id)}
  onKeyDown={(e) => {
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      handleSort(id);
    }
  }}
  aria-sort={...}
>
```

**Selection header checkbox (line 58):** Keep `<Checkbox role="columnheader">` as-is; it is already keyboard-operable.

### File: `components/shared/data-table/components/data-table.tsx`

**Remove three `useEffect`s (lines 143-173):**

1. Effect keyed on `deleteMutation.isSuccess` → move toast logic to `onSuccess` callback in `useDataTable` hook's `deleteMutation`.
2. Effect keyed on `deleteMutation.isError` → move toast logic to `onError` callback.
3. Effect keyed on `deleteMutation.isSuccess`/`isPending` closing dialog → move dialog close + `deleteIds` clear to `onSettled` or `onSuccess`.

**Delete mutation in hook (`use-data-table.ts`):** Add `onSuccess`, `onError`, `onSettled` to `useMutation` that call `toast.add(...)` and manage dialog state. The hook needs access to `toast` and dialog state, or the callbacks should be passed in from `data-table.tsx`.

**Option A:** Pass `onSuccess`/`onError` callbacks from `data-table.tsx` into `useDataTable` via props.
**Option B:** Move toast + dialog logic entirely into `data-table.tsx` and keep the hook's `deleteMutation` without side-effect callbacks, then call `toast.add` in `data-table.tsx`'s event handlers.

Preferred: Option B — keep the hook pure (no toast imports), and handle toasts/dialog in `data-table.tsx` using `deleteMutation.isSuccess`/`isError` via `useEffect`→callbacks migration OR by using `onSuccess`/`onError` passed to `useMutation` from `data-table.tsx`.

### File: `components/shared/data-table/types.ts`

No changes expected. `DataTableProps<T>` already has `queryKey`, `columns`, `fetchPage`, `getRowId`, etc.

## Acceptance criteria

1. Data table rows are keyboard-focusable (`tabIndex={0}`) and activatable via Enter and Space.
2. Column headers are keyboard-focusable and trigger sort on Enter/Space.
3. Query key is `[...queryKey, "list"]` only — no `JSON.stringify(sorting/filters/search)` in the key.
4. Sorting/filtering/searching refetches against the same cache key (no cache fragmentation).
5. Deletion toasts and dialog close are triggered by `useMutation` lifecycle callbacks, not `useEffect` keyed on `isSuccess`/`isError`.
6. `useDataTable` hook exposes a `queryOptions` factory (or equivalent) for reuse by callers.
7. Virtualization preserved: absolutely positioned rows keep `top`, `left`, `right`, `height` styles; virtualizer count/getScrollElement/estimateSize unchanged; scroll container (`scrollRef`) unchanged.
8. Horizontal scroll preserved: `gridTemplateColumns`, row `minWidth: "max-content"`/`width: "100%"`, cell padding/borders, sticky selection/actions columns unchanged.
9. Skeleton rows match real row grid exactly (columns, borders, padding, sticky columns) in both virtualized and non-virtualized paths.
10. No layout shift during loading: outer container dimensions remain stable between skeleton and real states.
11. `pnpm typecheck` passes; no `.env` files created; pre-push compliance passes.

## Alternatives considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| Replace div-grid with semantic `<table>` | Best native a11y, least custom ARIA | Virtualization requires grid layout; `<tr>` cannot be `<button>`; would block on virtualization redesign | Rejected — keyboard-operable divs for virtualized tables; semantic table only where virtualization is off |
| Keep query-key fragmentation, add `gcTime` tuning | Minimal code change | Cache still fragmented; repeated refetches on sort/filter change | Rejected — root cause not addressed |
| Keep effects, add `useEffect` guards | Minimal change | Effects still run after commit; logic scattered | Rejected |
| Move toast logic into hook (`useDataTable` imports toast) | Side effects colocated with mutation | Couples data hook to UI toast implementation; harder to test | Rejected — keep hook UI-agnostic |

## Consequences

### Positive

- Keyboard users can navigate rows and sort columns.
- Cache hits on sort/filter changes reduce refetches and network usage.
- Mutation side effects fire predictably on settlement; no flash-of-wrong-state.
- `queryOptions` factory enables reuse across callers and consistent invalidation.
- Loading states remain layout-stable (no CLS).

### Negative

- More markup per interactive element (`tabIndex`, `onKeyDown`).
- `data-table.tsx` must pass callbacks into `useDataTable` or manage toast state separately.
- Virtualized tables remain div-based; semantic `<table>` not adopted for virtualized views.

### Neutral / Risks

- `tabIndex={0}` on many rows may affect tab order; verify with screen readers.
- Row `onKeyDown` must not interfere with checkbox/Space (checkbox cells stop propagation).
- Existing tests may assert on effect-driven toast timing; update tests to assert on mutation lifecycle.

## Links

- `components/shared/data-table/hooks/use-data-table.ts` — query key, factory, select-all effect
- `components/shared/data-table/components/data-table-body.tsx` — row markup, skeletons
- `components/shared/data-table/components/data-table-header.tsx` — header markup
- `components/shared/data-table/components/data-table.tsx` — mutation effects, dialog state
- ADR-0027 — original DataTable architecture decision
- ADR-0036 — semantic HTML for interactive elements
- ADR-0037 — eliminate fetch-on-render and derived state
- ADR-0038 — centralize query options factories
- ADR-0039 — fix DataTable query-key cache bloat
