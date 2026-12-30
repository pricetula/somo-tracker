import { describe, expect, it, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import AcademicYearTermsAddView from './academic-year-terms-add-view';

vi.mock('next/navigation', () => ({
  useRouter: () => ({ push: vi.fn(), back: vi.fn() }),
}));

vi.mock('@/features/academic-years', () => ({
  useCreateAcademicYear: () => ({
    mutateAsync: vi.fn().mockResolvedValue({ id: 'year-uuid-1' }),
    isPending: false,
    error: null,
  }),
}));

vi.mock('@/features/academic-terms', () => ({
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
      <AcademicYearTermsAddView exitHref="/academic-years" />
    </QueryClientProvider>
  );
}

describe('AcademicYearTermsAddView', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('renders year label input and calendar', () => {
    render(<FormHarness />);

    expect(screen.getByPlaceholderText('e.g. 2027')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Save academic year/i })).toBeDisabled();
  });

  it('shows validation error when year label is empty', async () => {
    render(<FormHarness />);

    fireEvent.click(screen.getByRole('button', { name: /Save academic year/i }));

    await waitFor(() => {
      expect(screen.getByText('Year label is required')).toBeInTheDocument();
    });
  });

  it('updates year label input', () => {
    render(<FormHarness />);

    const input = screen.getByPlaceholderText('e.g. 2027');
    fireEvent.change(input, { target: { value: '2027' } });

    expect(input).toHaveValue('2027');
  });

  it('shows placeholder before any terms are confirmed', () => {
    render(<FormHarness />);

    expect(
      screen.getByText(/No terms confirmed yet/i),
    ).toBeInTheDocument();
  });
})
