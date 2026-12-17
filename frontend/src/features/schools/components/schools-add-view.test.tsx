import { describe, expect, it, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { FormProvider, useForm } from 'react-hook-form'

import SchoolsAddView from './schools-add-view'
import type { SchoolCreateFormValues } from '@/features/schools/schemas/school.schema'

vi.mock('next/navigation', () => ({
  useRouter: () => ({ push: vi.fn(), back: vi.fn() }),
}))

// Mock the feature hooks so the view renders in isolation, while keeping the real
// combobox components exported from the same modules.
vi.mock('@/features/schools', () => ({
  useCreateSchool: () => ({
    mutateAsync: vi.fn().mockResolvedValue(undefined),
    isPending: false,
    error: null,
  }),
}))

vi.mock('@/features/countries', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/features/countries')>()
  return {
    ...actual,
    useCountries: () => ({
      data: [
        { id: 'c1', name: 'Canada', code: 'CA' },
        { id: 'c2', name: 'United States', code: 'US' },
      ],
      isPending: false,
    }),
  }
})

vi.mock('@/features/education-systems', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/features/education-systems')>()
  return {
    ...actual,
    useEducationSystems: () => ({
      data: [
        { id: 'e1', name: 'International Baccalaureate', countryId: 'c1', countryName: 'Canada', countryCode: 'CA' },
        { id: 'e2', name: 'American Curriculum', countryId: 'c2', countryName: 'United States', countryCode: 'US' },
      ],
      isPending: false,
    }),
  }
})

function FormHarness() {
  const form = useForm<SchoolCreateFormValues>({
    defaultValues: { name: '', countryId: '', educationSystemId: '' },
  })
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })

  return (
    <QueryClientProvider client={queryClient}>
      <FormProvider {...form}>
        <SchoolsAddView exitHref="/schools" />
      </FormProvider>
    </QueryClientProvider>
  )
}

describe('SchoolsAddView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders the school name input and both comboboxes inside FormProvider', () => {
    render(<FormHarness />)

    expect(screen.getByPlaceholderText('e.g. Lincoln High School')).toBeInTheDocument()
    expect(screen.getByPlaceholderText('Select a country')).toBeInTheDocument()
    expect(screen.getByPlaceholderText('Select an education system')).toBeInTheDocument()
  })

  it('displays the label (not the id) after selecting a country', () => {
    render(<FormHarness />)

    const countryInput = screen.getByPlaceholderText('Select a country')
    const countryTrigger = screen.getAllByRole('button')[0]
    fireEvent.click(countryTrigger)
    fireEvent.click(screen.getByText('Canada'))

    expect(countryInput).toHaveValue('Canada')
    expect(countryInput).not.toHaveValue('c1')
  })

  it('displays the label (not the id) after selecting an education system', () => {
    render(<FormHarness />)

    const esInput = screen.getByPlaceholderText('Select an education system')
    const esTrigger = screen.getAllByRole('button')[1]
    fireEvent.click(esTrigger)
    fireEvent.click(screen.getByText('International Baccalaureate'))

    expect(esInput).toHaveValue('International Baccalaureate')
    expect(esInput).not.toHaveValue('e1')
  })
})
