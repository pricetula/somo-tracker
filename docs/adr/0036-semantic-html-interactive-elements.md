# ADR-0036: Semantic HTML for interactive elements

## Metadata

| Field      | Value                          |
| ---------- | ------------------------------ |
| id         | ADR-0036                       |
| title      | Semantic HTML for interactive elements |
| status     | proposed                       |
| date       | 2026-01-01                     |
| author     | frontend                       |
| deciders   | frontend                       |
| relates_to | ADR-0037, ADR-0042             |

## Status

proposed

## Context

Several components render interactive affordances using non-semantic HTML, making them unreachable by keyboard and invisible to assistive technology:

- `components/shared/mode-toggle/mode-toggle.tsx:61-63` — bare `<SunIcon>`, `<MoonIcon>`, `<MonitorIcon>` elements with `onClick` handlers. SVGs are not focusable, have no `role="button"`, no `tabIndex`, and no Enter/Space support. Screen-reader and keyboard users cannot change the theme at all.
- `components/shared/data-table/components/data-table-body.tsx:89` — rows are `<div role="row" onClick={handleRowClick}>`. A `div` is not keyboard-focusable and lacks Enter/Space activation, so row navigation is mouse-only.
- `components/shared/data-table/components/data-table-header.tsx:76` — column headers are `<div role="columnheader" onClick={() => handleSort(id)}>` with the same keyboard gaps.
- `components/shared/app-sidebar/nav-user.tsx:123` and `components/shared/app-sidebar/school-switcher.tsx:148,212,236` — `<DropdownMenuItem onClick={...}>` instead of `onSelect`, which bypasses the menu's focus management and a11y contract.
- `features/subjects/components/subjects-table.tsx:51,54,57` — `<Button onClick={() => {}}>` no-op placeholder buttons.

A semantic shadcn `<table>` primitive already exists at `components/ui/table.tsx` but has **zero imports** — the custom div-grid reimplements a table badly and inaccessibly.

## Decision

All interactive elements must use semantic, keyboard-operable HTML:

1. **Theme switcher** — Replace bare SVG `onClick`s with a real `<button>` (or `DropdownMenuTrigger` → `DropdownMenuItem`s) so each option is focusable and activatable via Enter/Space.
2. **Data table rows** — Make each row a focusable `<button role="row" tabIndex={0}>` with `onKeyDown` handling Enter and Space, or migrate to semantic `<table>/<tr>/<td>` where virtualization is not required.
3. **Data table headers** — Use semantic `<th scope="col">` (or `<button role="columnheader">` if kept as divs) with Enter/Space sort activation.
4. **Dropdown menu items** — Use `onSelect` instead of `onClick` so the menu closes and focus returns correctly.
5. **No-op buttons** — Remove placeholder `<Button onClick={() => {}}>` or wire them to real actions.

Where the existing `components/ui/table.tsx` primitive fits (non-virtualized tables), adopt it instead of the div-grid.

## Alternatives Considered

| Alternative | Pros | Cons | Why rejected |
|-------------|------|------|--------------|
| Keep divs + ARIA roles + manual keyboard handling | Minimal markup change | Still fragile; reinvents native button semantics; easy to get wrong | Rejected — native HTML is more robust |
| Replace everything with semantic `<table>` immediately | Best a11y, least code | Virtualized tables need grid layout; would block on virtualization work | Rejected — do semantic where possible, keyboard-operable divs where virtualization requires grid |
| Add `role="button"` + `tabIndex` only | Better than nothing | Still misses Enter/Space, focus styles, screen-reader announcements | Rejected — half-measure |

## Consequences

### Positive

- Keyboard users can toggle theme, sort columns, and activate rows.
- Screen readers announce buttons/links correctly instead of generic groups.
- Fewer custom ARIA contracts to maintain.

### Negative

- Virtualized table rows need explicit `tabIndex` + key handling since `<tr>` cannot be a `<button>`.
- Slightly more markup per interactive element.

### Neutral / Risks

- Visual appearance unchanged; only interaction semantics change.
- Must verify sorting/row-click still works after replacing `onClick` divs.

## Links

- [Finding: bare SVG icons with onClick — ModeToggle](#)
- [Finding: non-semantic div-table — DataTableBody / DataTableHeader](#)
- [Finding: DropdownMenuItem onClick instead of onSelect](#)
- `components/ui/table.tsx` — existing unused semantic table primitive
