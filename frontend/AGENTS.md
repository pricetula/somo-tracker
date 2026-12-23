# Frontend Agent Rules

This file takes precedence over the root `AGENTS.md` for anything under `frontend/`. The root file still governs git conventions (conventional commits, pre-push compliance, no secrets in git).

Rules marked **MUST / NEVER** are hard rules. Everything else is a strong default: deviate only with a stated reason.

## Stack

- Next.js 16+ (App Router), React 19, TypeScript (strict), Tailwind CSS, shadcn/ui (Base UI variant).
- TanStack Query for all client-side server state.
- react-hook-form + zod for forms. lucide-react for icons.
- BFF pattern: route handlers under `src/app/api/` proxy to the Go backend. The Go backend sets session cookies on responses forwarded through Next.js. Auth guarding is already implemented; do not modify or re-implement it.
- API types are **generated** from the backend OpenAPI spec (`backend/docs/swagger.json`) via `make generate-frontend-types`. Generated types live in `src/lib/generated/` and must never be hand-edited. Feature-facing types (camelCase) live in `features/<module>/types/` and import from generated wire-format types.
- Package manager: pnpm. This is a monorepo, and all commands run from `frontend/`.

## Commands

```
cd frontend
pnpm dev
pnpm build
pnpm typecheck
pnpm lint
pnpm test                 # all tests
pnpm test <path>          # single file
```

**Definition of done:** `pnpm typecheck`, `pnpm lint`, and `pnpm test` all pass before a task is declared complete.

## Directory Map

```
frontend/
├── AGENTS.md
├── components.json
└── src/
    ├── app/                          # ROUTING ONLY (see "App Directory Rules")
    │   ├── layout.tsx
    │   ├── error.tsx
    │   ├── not-found.tsx
    │   ├── (public)/                 # login, onboarding, etc.
    │   │   └── <route>/page.tsx
    │   ├── (app)/                    # authenticated shell
    │   │   ├── layout.tsx            # renders {children} and {overlay}
    │   │   ├── @overlay/             # single slot for all dialogs and side panels
    │   │   │   ├── default.tsx       # return null
    │   │   │   ├── error.tsx
    │   │   │   ├── [...catchAll]/page.tsx   # return null (closes overlay on soft nav)
    │   │   │   └── (.)<module>/
    │   │   │       ├── add/page.tsx          # renders <Module>AddDialog
    │   │   │       └── [id]/page.tsx         # renders <Module>DetailSheet
    │   │   └── <module>/
    │   │       ├── page.tsx          # list
    │   │       ├── loading.tsx
    │   │       ├── error.tsx
    │   │       ├── add/page.tsx      # full page (hard refresh)
    │   │       └── [id]/page.tsx     # full page (hard refresh)
    │   └── api/
    │       └── <module>/route.ts     # thin BFF proxy handlers
    │
    ├── features/
    │   └── <module>/
    │       ├── api/
    │       │   ├── <module>.api.ts   # plain async fetchers, no React
    │       │   └── <module>.keys.ts  # query key factory
    │       ├── hooks/
    │       │   ├── use-<thing>.ts    # useQuery wrappers
    │       │   └── use-<action>.ts   # useMutation wrappers (own invalidation)
    │       ├── components/
    │       │   ├── <module>-add-view.tsx       # content, container-agnostic
    │       │   ├── <module>-detail-view.tsx    # content, container-agnostic
    │       │   ├── <module>-add-dialog.tsx     # shadcn Dialog around the add view
    │       │   ├── <module>-detail-sheet.tsx   # shadcn Sheet around the detail view
    │       │   └── ...               # one component per file
    │       ├── schemas/
    │       │   └── <thing>.schema.ts # zod; infer types with z.infer
    │       ├── types/
    │       │   └── index.ts
    │       └── index.ts              # the module's public surface
    │
    ├── components/
    │   ├── ui/                       # shadcn CLI only
    │   ├── layout/                   # app shell, sidebar, page-shell, page-header
    │   └── providers/                # QueryClientProvider, theme, toaster
    ├── hooks/                        # generic hooks (use-debounce, use-media-query)
    ├── lib/
    │   ├── api-client.ts             # shared fetch wrapper (errors, JSON, credentials)
    │   ├── generated/                # API types generated from backend OpenAPI spec (DO NOT EDIT)
    │   │   └── api.ts
    │   ├── query-client.ts           # QueryClient factory and defaults
    │   ├── utils.ts                  # cn()
    │   └── server/                   # server-only: BFF proxy helper, cookie forwarding
    ├── types/                        # truly global types (ApiError, Paginated<T>)
    └── config/                       # nav items, constants
```

### Naming

- Directories and files are kebab-case. The directory is `features/` (plural).
- Role suffixes: `.api.ts`, `.keys.ts`, `.schema.ts`. Hooks are `use-*.ts`.
- Tests are colocated as `*.test.ts(x)` next to the file under test.

### Dependency direction

- `app/` may import from `features/`, `components/`, `hooks/`, `lib/`, `types/`, `config/`.
- `features/` may import from `components/`, `hooks/`, `lib/`, `types/`, `config/`. NEVER from `app/`.
- A feature MUST NOT import another feature's internals. Cross-feature use goes through the other feature's `index.ts` only.
- `components/`, `hooks/`, and `lib/` NEVER import from `features/`.
- Files in `lib/server/` start with `import "server-only"`.

### Module hygiene

- Export from `index.ts` only what other code needs. Everything else is private.
- Do not create empty folders. Add `schemas/` or `types/` only when the module needs them.
- Promote code to `components/` or `hooks/` when a second feature needs it, not before.
- When a module's `components/` exceeds about 10 files, group by sub-domain (`components/invoice-table/`), not by kind.

## App Directory Rules (routing only)

- `src/app/` MAY contain only: `page.tsx`, `layout.tsx`, `loading.tsx`, `error.tsx`, `not-found.tsx`, `default.tsx`, `route.ts`.
- NEVER put components, hooks, `_components` folders, providers, or utilities in `src/app/`.
- Page files contain no logic, only composition. Aim for under 15 lines.
- Server components by default. `"use client"` goes in feature components, as low in the tree as possible, never in page files.
- Next 16: `params` and `searchParams` are Promises. Always `await` them.
- Every route segment has its own `error.tsx`, and major routes also get `loading.tsx`.
- Route handlers in `app/api/` stay thin: validate, forward through the `lib/server` proxy helper, return. No business logic.
- Enforce this with a CI check that fails if `src/app/` contains a file outside the allowlist.

## Intercepted Routes (add dialogs and detail panels)

`/<module>/add` opens as a dialog and `/<module>/[id]` opens as a right-side sheet when navigated to from within the app. On a hard refresh, direct visit, or new-tab open, both render as full pages.

The full-page route and the intercepted route render the **same `*-view` component**. Only the container differs.

**shadcn only.** Overlays are built from the installed shadcn `Dialog` and `Sheet` components and nothing else. NEVER create custom overlay, modal, dialog, sheet, or portal components, and NEVER use another overlay library.

### Route files per resource

| Purpose            | Path                                           | Renders                   |
| ------------------ | ---------------------------------------------- | ------------------------- |
| Add, full page     | `app/(app)/<module>/add/page.tsx`              | `PageShell` + add view    |
| Add, dialog        | `app/(app)/@overlay/(.)<module>/add/page.tsx`  | `<Module>AddDialog`       |
| Detail, full page  | `app/(app)/<module>/[id]/page.tsx`             | `PageShell` + detail view |
| Detail, side panel | `app/(app)/@overlay/(.)<module>/[id]/page.tsx` | `<Module>DetailSheet`     |

Files in `features/<module>/components/`:

- `<module>-add-view.tsx` and `<module>-detail-view.tsx`: the content.
- `<module>-add-dialog.tsx` and `<module>-detail-sheet.tsx`: thin client containers that compose shadcn `Dialog` / `Sheet` around the view.

### The `@overlay` slot

- ONE `@overlay` slot serves all modules. Do not create `@modal` or `@panel` slots.
- `(app)/layout.tsx` renders both `{children}` and `{overlay}`.
- The slot MUST contain:
  - `default.tsx` returning `null` (nothing open on initial load).
  - `[...catchAll]/page.tsx` returning `null` (closes the overlay on soft navigation elsewhere).
  - `error.tsx` (a failed overlay must not take down the page underneath).
- `(.)` matches **route segments**, not folders. Slots (`@overlay`) and route groups (`(app)`) are not segments, so `@overlay/(.)invoices/add` intercepts `/invoices/add`.

### Containers (`*-dialog.tsx`, `*-sheet.tsx`)

- Compose only shadcn parts: `Dialog`, `DialogContent`, `DialogHeader`, `DialogTitle`, `DialogDescription` (or the `Sheet` equivalents). No custom wrappers around them.
- Client component. Controlled with local `open` state, initially `true`.
- Closing: `onOpenChange` sets `open` to `false`. `onOpenChangeComplete` calls `router.back()` once the exit animation has finished, so history pops after the animation.
- Always render a `DialogTitle` / `SheetTitle` (use `sr-only` if the view has its own heading) for accessibility.
- Pass the view `onExit={() => setOpen(false)}` so submit, cancel, and close buttons all take the same animated path.
- If the generated `dialog.tsx` or `sheet.tsx` does not forward `onOpenChangeComplete`, do NOT edit them. Re-add via the shadcn CLI.

### Views

- Views know nothing about whether they render in a dialog, a sheet, or a page.
- Props: `exitHref: string` (required) and `onExit?: () => void`.
- On cancel or success, a view calls `onExit` if provided, otherwise `router.push(exitHref)`. This is the only navigation a view performs. NEVER call `router.back()` in a view.
- Cancel and close actions are labelled `Button`s.

### Pages

- Page files are server components under ~15 lines. `params` is a Promise: `await` it.
- Navigate to overlay routes with `<Link>`. Plain `<a>` tags, reloads, and new tabs skip interception and show the full page. This is intended.

### Examples

```tsx
// features/invoices/components/invoice-add-dialog.tsx
"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { InvoiceAddView } from "./invoice-add-view";

export function InvoiceAddDialog() {
  const router = useRouter();
  const [open, setOpen] = useState(true);

  return (
    <Dialog
      open={open}
      onOpenChange={setOpen}
      onOpenChangeComplete={(isOpen) => {
        if (!isOpen) router.back();
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Add invoice</DialogTitle>
        </DialogHeader>
        <InvoiceAddView exitHref="/invoices" onExit={() => setOpen(false)} />
      </DialogContent>
    </Dialog>
  );
}
```

```tsx
// app/(app)/invoices/add/page.tsx
export default function Page() {
  return (
    <PageShell title="Add invoice">
      <InvoiceAddView exitHref="/invoices" />
    </PageShell>
  );
}

// app/(app)/@overlay/(.)invoices/add/page.tsx
export default function Page() {
  return <InvoiceAddDialog />;
}

// app/(app)/invoices/[id]/page.tsx
export default async function Page({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return (
    <PageShell title="Invoice">
      <InvoiceDetailView id={id} exitHref="/invoices" />
    </PageShell>
  );
}

// app/(app)/@overlay/(.)invoices/[id]/page.tsx
export default async function Page({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return <InvoiceDetailSheet id={id} />;
}
```

`<Module>DetailSheet` follows the same shape as the dialog, using `Sheet`, `SheetContent`, `SheetHeader`, and `SheetTitle`.

### DataTable Add Flow (`addUrl` prop)

The shared `DataTable` component accepts an `addUrl` prop. When provided, it renders a `+ Add` link button in the toolbar that navigates to that URL.

**Wiring `addUrl` to an intercepted add dialog:**

1. Set `addUrl="/<module>/add"` on the list page's `DataTable`.
2. The link goes to `/<module>/add`, which the `@overlay/(.)<module>/add/page.tsx` slot intercepts as a dialog (per the "Intercepted Routes" section above).
3. On hard refresh / new tab, `/<module>/add` renders as a full page instead — both work because the dialog page and full page render the same container around the same view.

Example:

```tsx
// app/(app)/students/page.tsx
export default function StudentsListPage() {
  return (
    <PageShell title="Students">
      <DataTable<Student>
        id="students-table"
        queryKey={studentKeys.list()}
        columns={studentColumns}
        fetchPage={listStudentsPage}
        getRowId={getStudentId}
        addUrl="/students/add"   // renders + Add button in toolbar
        renderRowActions={renderRowActions}
        onDelete={onDelete}
      />
    </PageShell>
  );
}
```

**Do not** also render a separate `<Link href="/<module>/add"><Button>Add</Button></Link>` alongside `addUrl` — that's a duplicate action. Pick one: `addUrl` for the toolbar button, or a Link button in the page header if you prefer placement outside the DataTable.

**The same `exitHref` contract applies:** when the add dialog closes after success, the view calls `onExit` → `router.push("/<module>")` to return to the list.

### Testing

Each resource has one Playwright test: click through from the list and expect the overlay, then reload and expect the full page. This behavior regresses silently.

## Data Fetching (TanStack Query)

- Components NEVER call `fetch` or `api/` functions directly. They go through hooks in `hooks/`.
- Fetchers in `api/` are plain async functions using `lib/api-client.ts`, typed from `types/`, and contain no React.
- Each module has one key factory in `api/<module>.keys.ts` (e.g. `invoiceKeys.list(filters)`, `invoiceKeys.detail(id)`). NEVER write inline key arrays.
- Mutation hooks own their invalidation via the key factory.
- API mutations pass IDs in the request body, not only in URL params.
- The `QueryClient` comes from `lib/query-client.ts`. Do not construct ad-hoc clients.
- Prefetch on the server only when it removes a visible loading state, and hydrate via `HydrationBoundary`.

## Generated API Types

API types are generated from the backend OpenAPI spec (`backend/docs/swagger.json`) and must never be hand-edited.

### Regenerating types

1. Add swagger (`@Router`, `@Summary`, `@Param`, etc.) annotations to new or changed backend handler endpoints.
2. Run `make generate-swag` to regenerate `backend/docs/swagger.json` and `swagger.yaml`.
3. Run `make generate-frontend-types` (runs `frontend/scripts/gen-types.mjs`) to regenerate `frontend/src/lib/generated/api.ts`.
4. `make generate-check` (part of CI pre-push) fails if generated types have uncommitted changes — commit them before pushing.

### Using generated types

- Import wire-format (snake_case) types from `@/lib/generated/api` (`components["schemas"]["..."]`).
- Define frontend-facing (camelCase) types in `features/<module>/types/index.ts` that reference generated types.
- Fetchers in `features/<module>/api/<module>.api.ts` map snake_case → camelCase before returning to hooks/components.
- Never hand-edit `src/lib/generated/api.ts` — changes will be overwritten on regeneration.

## Components

- One component per file. Flat layout tree, no div soup.
- Do not wrap elements or shadcn primitives in a `div` unless it introduces an active Grid/Flex container or a concrete layout padding step. Prefer React Fragments for sibling returns.
- Use shadcn compound components (`DialogHeader`, `DialogContent`, `FormField`, etc.) instead of custom wrapper nodes. Names are PascalCase concatenated, not dot notation.
- Spacing comes from `space-y-*` and `gap-*`. `p-*` is allowed on the page container only.

```tsx
// Bad
<div><div><Label>Name</Label></div><div><Input /></div></div>

// Good
<div className="space-y-2">
  <Label>Name</Label>
  <Input />
</div>
```

## shadcn/ui

- Primitives live in `src/components/ui/` and are added ONLY via `pnpm dlx shadcn@latest add <component>`.
- NEVER hand-edit files in `src/components/ui/`. Fix bugs, type errors, and warnings by re-adding or upgrading via the CLI. If a component mismatches its underlying library (e.g. `react-day-picker`), update the library or re-add the component.
- This project uses the **Base UI** variant. Use `render={<Component />}` for element composition. **NEVER use `asChild`.** Lint blocks it.

### shadcn-only components

Every UI element is a shadcn component, for consistency. If the primitive you need is not installed, add it via the CLI. NEVER hand-roll a substitute, and NEVER reach for another UI library. This includes overlays: dialogs and sheets are the shadcn `Dialog` and `Sheet`, never custom or third-party modals, drawers, or portals.

| Need                    | Use                                                 | NEVER use                                             |
| ----------------------- | --------------------------------------------------- | ----------------------------------------------------- |
| Choosing from options   | `Combobox`                                          | native `<select>`, shadcn `Select`, custom dropdowns  |
| Picking a date          | `Calendar` inside a `Popover` (date picker pattern) | `<input type="date">`, text inputs for dates          |
| Single-line text        | `Input`                                             | native `<input>`                                      |
| Multi-line text         | `Textarea`                                          | native `<textarea>`                                   |
| Actions                 | `Button`                                            | native `<button>`, styled `<a>` or `<div>` as buttons |
| Checkbox, radio, switch | `Checkbox`, `RadioGroup`, `Switch`                  | native inputs                                         |
| Labels and field wiring | `Label`, `Form`/`Field` primitives                  | bare `<label>`                                        |
| Dialogs (add/edit)      | `Dialog`                                            | custom modals, other overlay libraries                |
| Side panels (detail)    | `Sheet`                                             | custom drawers, other overlay libraries               |

- Single-select and multi-select both use `Combobox`. Wire it to react-hook-form through a `FormField`/`Controller`.
- Date ranges use `Calendar` in range mode. Dates are stored as ISO strings or `Date` objects in the form and validated in the zod schema.
- Buttons that navigate use `<Button render={<Link href="..." />}>`, never `asChild`.
- Wrap a repeated combination (e.g. a combobox bound to a form field and an API-backed option list) in a reusable component in `components/` once a second feature needs it. Do not rebuild it per feature.

## Styling

- NEVER use hardcoded hex/RGB values or arbitrary Tailwind color classes (`bg-[#fff]`, `bg-slate-100`, `text-blue-600`).
- Use semantic tokens only:
  - Backgrounds: `bg-background`, `bg-muted`, `bg-muted/30`
  - Text: `text-foreground`, `text-muted-foreground`
  - Accents: `bg-primary`, `text-primary-foreground`
  - Status: `text-destructive`, `text-emerald-600` (success)
- <!-- TODO: define a `--success` (and `--warning`) token and replace `text-emerald-600` with `text-success`, so the rule has no exceptions. -->
- No custom Tailwind colors in `tailwind` config or CSS beyond the semantic variables.

### Layout style

- No cards or borders to separate page sections: do not use `border`, `bg-card`, or `shadow` on layout you write. (Untouched shadcn primitives such as `Input`, `Combobox`, `Dialog`, and `Sheet` keep their own internal borders and shadows.)
- Separate sections with whitespace (`space-y-6`, `gap-4`) and typographic hierarchy (`font-medium text-muted-foreground`).
- Stack sections vertically, each with an `<h2>` or `<h3>`. Do not use `<Tabs>` to split page content. Sub-navigation belongs in the sidebar or in feature-level route pages.
- Whitespace-only designs lose focus and contrast cues easily: keep visible focus rings, label every form field, and manage focus in dialogs and sheets.
- No "dumb back buttons" (no ArrowLeft icons in pages or features). Navigation goes through the sidebar and breadcrumbs. Cancel and close actions are labelled buttons that call the view's `onExit` (see "Intercepted Routes").

## Forms

- Follow the onboarding-form pattern: react-hook-form + zod. <!-- TODO: add the path to the reference file, e.g. src/features/onboarding/components/onboarding-form.tsx -->
- Schemas live in `features/<module>/schemas/`. Derive form types with `z.infer`. Do not duplicate them in `types/`.
- Disable submit while the mutation is pending. Surface field errors inline and request errors as a user-facing message.

## Error Handling

- Every async handler has try/catch. Error states render user-facing messages, never raw errors.
- Error boundaries: every route segment has `error.tsx`. A failed overlay must not take down the underlying page.

## Turnstile

- Keep the token in state. The submit button is disabled until a token exists.
- Clear the token on widget expiry or error. Reset the widget and clear the token after every submit attempt.
- Send the token to the backend as `turnstile_token` alongside `email`.
- A 403 or 502 from verification shows a specific message. <!-- TODO: list the exact copy for each. -->

## Required Configuration

Defined in `.env.example`. Only list variables with no default.

| Variable              | Description                   |
| --------------------- | ----------------------------- |
| `API_URL`             | Backend API URL               |
| `APP_URL`             | Public frontend URL           |
| `SESSION_COOKIE_NAME` | Must match backend            |
| `APP_ENV`             | `development` or `production` |

## Enforcement (tooling over prose)

Anything checkable should be a lint or CI rule. Aim for these, and treat a failure as a task failure:

- ESLint `no-restricted-syntax`: `asChild`.
- ESLint/Tailwind rule: arbitrary color values and non-semantic palette classes.
- `no-restricted-imports`: icon libraries other than `lucide-react`.
- `no-restricted-imports`: Base UI primitives (`@base-ui/react/*`) and any other overlay, modal, or drawer library outside `src/components/ui/`.
- ESLint `no-restricted-syntax`: native `<input>`, `<textarea>`, `<select>`, and `<button>` JSX outside `src/components/ui/`, and any `type="date"`.
- `eslint-plugin-boundaries` (or import zones): the dependency direction rules above.
- CI check: `src/app/` contains only allowlisted filenames.
- CI check: `src/components/ui/` matches CLI output (no hand edits).

## Adding a Resource: Checklist

1. `features/<module>/` with `api/`, `hooks/`, `components/`, `schemas/`, `types/`, `index.ts`.
2. Add swagger annotations to backend handler endpoints; run `make generate-swag` and `make generate-frontend-types` to regenerate types.
3. Define frontend-facing types in `features/<module>/types/` referencing generated wire-format types from `@/lib/generated/api`.
4. BFF handler: `app/api/<module>/route.ts`.
5. Key factory, fetchers, query and mutation hooks.
6. `<module>-add-view.tsx` and `<module>-detail-view.tsx` (props `exitHref`, `onExit`), plus the `<module>-add-dialog.tsx` and `<module>-detail-sheet.tsx` containers built from shadcn `Dialog` and `Sheet`.
7. Four route files (add and detail, full-page and `@overlay`) plus list `page.tsx`, `loading.tsx`, `error.tsx`.
8. Playwright test for overlay and hard-refresh behavior.
9. `pnpm typecheck && pnpm lint && pnpm test`.

<!-- BEGIN:nextjs-agent-rules -->

## This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` (resolved from this file's directory; in monorepos the `next` package may not be visible from the repo root) before writing any code. Heed deprecation notices.

This block is written and re-added by `next dev` — verify at `node_modules/next/dist/server/lib/generate-agent-files.js`. Removing it from a diff only re-creates the uncommitted change; committing it with your work keeps the tree clean.

<!-- END:nextjs-agent-rules -->
