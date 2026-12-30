import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

import AcademicYearTermsAddView from "./academic-year-terms-add-view";

vi.mock("next/navigation", () => ({
  useRouter: () => ({ push: vi.fn(), back: vi.fn() }),
}));

vi.mock("@/features/academic-years", () => ({
  useCreateAcademicYear: () => ({
    mutateAsync: vi.fn().mockResolvedValue({ id: "year-uuid-1" }),
    isPending: false,
    error: null,
  }),
}));

vi.mock("@/features/academic-terms", () => ({
  useCreateAcademicTerm: () => ({
    mutateAsync: vi.fn().mockResolvedValue(undefined),
    isPending: false,
    error: null,
  }),
}));

function FormHarness() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });

  return (
    <QueryClientProvider client={queryClient}>
      <AcademicYearTermsAddView />
    </QueryClientProvider>
  );
}

describe("AcademicYearTermsAddView", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("renders year label input and year date pickers", () => {
    render(<FormHarness />);

    expect(screen.getByPlaceholderText("e.g. 2027")).toBeInTheDocument();
    expect(screen.getByText(/Year start date/i)).toBeInTheDocument();
    expect(screen.getByText(/Year end date/i)).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: /Save academic year/i }),
    ).toBeDisabled();
  });

  it("shows validation errors when required fields are empty", async () => {
    render(<FormHarness />);

    fireEvent.click(
      screen.getByRole("button", { name: /Save academic year/i }),
    );

    await waitFor(() => {
      expect(screen.getByText("Year label is required")).toBeInTheDocument();
      expect(screen.getByText("Start date is required")).toBeInTheDocument();
      expect(screen.getByText("End date is required")).toBeInTheDocument();
    });
  });

  it("updates year label input", () => {
    render(<FormHarness />);

    const input = screen.getByPlaceholderText("e.g. 2027");
    fireEvent.change(input, { target: { value: "2027" } });

    expect(input).toHaveValue("2027");
  });

  it("opens the start date calendar when clicking the date picker trigger", () => {
    render(<FormHarness />);

    // Find the date picker trigger buttons (there are two: start and end)
    const dateButtons = screen.getAllByRole("button", {
      name: /Pick a date/,
    });
    expect(dateButtons).toHaveLength(2);

    fireEvent.click(dateButtons[0]);

    // Calendar dialog should open
    expect(screen.getByRole("dialog")).toBeInTheDocument();
  });

  it("shows a placeholder message before year dates are picked", () => {
    render(<FormHarness />);

    expect(
      screen.getByText(/Pick the year start and end dates above/i),
    ).toBeInTheDocument();
  });
});
