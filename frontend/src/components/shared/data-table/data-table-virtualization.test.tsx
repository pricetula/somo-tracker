import { describe, expect, it, vi, beforeEach, afterEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

import { DataTable } from "./components/data-table";
import type { ColumnDef } from "@tanstack/react-table";
import type { DataTablePage } from "./types";

vi.mock("next/navigation", () => ({
  useRouter: vi.fn(() => ({ push: vi.fn(), replace: vi.fn() })),
  useSearchParams: vi.fn(() => new URLSearchParams()),
  usePathname: vi.fn(() => "/test"),
}));

vi.mock("@/components/ui/toast", () => ({
  useToastManager: vi.fn(() => ({ add: vi.fn() })),
}));

type Invite = {
  id: string;
  email: string;
  status: string;
};

const columns: ColumnDef<any, Invite, unknown>[] = [
  { id: "email", accessorKey: "email", header: "Email" },
  { id: "status", accessorKey: "status", header: "Status" },
];

const buildPage = (overrides: Partial<DataTablePage<Invite>> = {}): DataTablePage<Invite> => ({
  data: [{ id: "1", email: "alice@example.com", status: "pending" }],
  nextCursor: null,
  hasMore: false,
  ...overrides,
});

const queryClient = new QueryClient({
  defaultOptions: { queries: { retry: false } },
});

// Virtual items returned by the mocked useVirtualizer. Controlled per-test so
// we don't render a row index into an empty `allRows` during initial load.
let virtualItems: { index: number; start: number; size: number }[] = [];

const renderTable = (overrides: Partial<Parameters<typeof DataTable>[0]> = {}) => {
  const Component = () => (
    <DataTable<Invite>
      id="invites-table"
      queryKey={["invites"]}
      columns={columns}
      fetchPage={vi.fn(async () => buildPage()) as any}
      getRowId={(row) => row.id}
      enableVirtualization
      pageSize={20}
      {...overrides}
    />
  );

  return render(
    <QueryClientProvider client={queryClient}>
      <Component />
    </QueryClientProvider>,
  );
};

// Capture the options passed to useVirtualizer so we can assert the scroll
// element resolver returns a real DOM node. The bug was that scrollRef was
// never returned from the hook and never attached to the scroll container, so
// getScrollElement() returned null, the virtualizer measured nothing,
// virtualRows was [], and no rows rendered — even though data was loaded.
const capturedGetScrollElement = vi.hoisted(() => vi.fn<[getScrollElement: () => unknown], void>());

vi.mock("@tanstack/react-virtual", async (importOriginal) => {
  const actual = await importOriginal<typeof import("@tanstack/react-virtual")>();
  return {
    ...actual,
    useVirtualizer: vi.fn((opts: any) => {
      capturedGetScrollElement(opts.getScrollElement);
      return {
        ...actual.useVirtualizer(opts),
        getVirtualItems: () => virtualItems,
        measure: vi.fn(),
        getTotalSize: () => 44,
      };
    }),
  };
});

describe("DataTable virtualization", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    queryClient.clear();
    capturedGetScrollElement.mockClear();
    virtualItems = [];
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("attaches the scroll ref so the virtualizer can measure rows", async () => {
    renderTable();

    await waitFor(() =>
      expect(capturedGetScrollElement).toHaveBeenCalled(),
    );

    const getScrollElement = capturedGetScrollElement.mock.calls[0][0];
    const element = getScrollElement();

    // Before the fix this was null: scrollRef was created but never returned
    // from useDataTable and never attached via ref={scrollRef}. The table
    // rendered zero rows despite having data.
    expect(element).toBeInstanceOf(HTMLElement);
  });

  it("renders fetched rows when virtualization is enabled", async () => {
    // Pre-populate the infinite-query cache so data is present on first render
    // (jsdom has a 0-height viewport, so the real virtualizer would return []).
    const infiniteQueryKey = [
      "invites",
      "list",
      JSON.stringify([]),
      JSON.stringify({}),
      JSON.stringify(""),
    ];
    queryClient.setQueryData(infiniteQueryKey, {
      pages: [buildPage()],
      pageParams: [null],
    });

    virtualItems = [{ index: 0, start: 0, size: 44 }];
    renderTable();

    await waitFor(() => expect(screen.getByText("alice@example.com")).toBeInTheDocument());
    await waitFor(() => expect(screen.getByText("pending")).toBeInTheDocument());

    const row = screen.getByText("alice@example.com").closest('[role="row"]');
    expect(row).toBeInTheDocument();
  });

  it("renders fetched rows when virtualization is disabled", async () => {
    renderTable({ enableVirtualization: false });

    await waitFor(() => expect(screen.getByText("alice@example.com")).toBeInTheDocument());
    await waitFor(() => expect(screen.getByText("pending")).toBeInTheDocument());

    const row = screen.getByText("alice@example.com").closest('[role="row"]');
    expect(row).toBeInTheDocument();
  });
});
