import { describe, expect, it, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { FormProvider, useForm } from 'react-hook-form'

import AcademicYearAddView from './academic-year-add-view'
import type { AcademicYearCreateFormValues } from '@/features/academic-years/schemas/academic-year.schema'

vi.mock('next/navigation', () => ({
  useRouter: () => ({ push: vi.fn(), back: vi.fn() }),
}))

vi.mock('@/features/academic-years', () => ({
  useCreateAcademicYear: () => ({
    mutateAsync: vi.fn().mockResolvedValue(undefined),
    isPending: false,
    error: null,
  }),
}))

function FormHarness() {
  const form = useForm<AcademicYearCreateFormValues>({
    defaultValues: { year_label: '', start_date: '', end_date: '' },
  })
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })

  return (
    <QueryClientProvider client={queryClient}>
      <FormProvider {...form}>
        <AcademicYearAddView exitHref="/academic-years" />
      </FormProvider>
    </QueryClientProvider>
  )
}

describe('AcademicYearAddView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders year label input and both date pickers', () => {
    render(<FormHarness />)

    expect(screen.getByPlaceholderText('e.g. 2025-2026')).toBeInTheDocument()
    expect(screen.getByLabelText(/Start date/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/End date/i)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Create year/i })).toBeInTheDocument()
  })

  it('submits the form with all three fields', async () => {
    const { mutateAsync } = vi.mocked(
      (await import('@/features/academic-years')).useCreateAcademicYear(),
    )

    render(<FormHarness />)

    fireEvent.change(screen.getByPlaceholderText('e.g. 2025-2026'), {
      target: { value: '2025-2026' },
    })

    // Open the start date picker and select a date
    const startTrigger = screen.getByLabelText(/Start date/i)
    fireEvent.click(startTrigger)
    fireEvent.click(screen.getByText('Sep 1, 2025'))

    // Open the end date picker and select a date
    const endTrigger = screen.getByLabelText(/End date/i)
    fireEvent.click(endTrigger)
    fireEvent.click(screen.getByText('Jun 30, 2026'))

    fireEvent.click(screen.getByRole('button', { name: /Create year/i }))

    await waitFor(() => {
      expect(mutateAsync).toHaveBeenCalledWith({
        year_label: '2025-2026',
        start_date: '2025-09-01',
        end_date: '2026-06-30',
      })
    })
  })

  it('shows validation errors when required fields are empty', async () => {
    render(<FormHarness />)

    fireEvent.click(screen.getByRole('button', { name: /Create year/i }))

    expect(
      screen.getByText('Year label is required'),
    ).toBeInTheDocument()
    expect(
      screen.getByText('Start date is required'),
    ).toBeInTheDocument()
    expect(
      screen.getByText('End date is required'),
    ).toBeInTheDocument()
  })
})
