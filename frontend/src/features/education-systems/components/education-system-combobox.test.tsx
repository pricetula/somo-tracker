import { describe, expect, it } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { FormProvider, useForm, useWatch } from 'react-hook-form'

import { EducationSystemCombobox } from './education-system-combobox'
import type { EducationSystem } from '../types/education-systems'

const systems: EducationSystem[] = [
  { id: 'e1', name: 'International Baccalaureate', countryId: 'c1', countryName: 'Canada', countryCode: 'CA' },
  { id: 'e2', name: 'American Curriculum', countryId: 'c2', countryName: 'United States', countryCode: 'US' },
  { id: 'e3', name: 'British Curriculum', countryId: 'c3', countryName: 'Brazil', countryCode: 'BR' },
]

function TestWrapper({ value }: { value?: string }) {
  const form = useForm({
    defaultValues: { educationSystemId: value ?? '' },
  })
  const educationSystemId = useWatch({
    control: form.control,
    name: 'educationSystemId',
  })

  return (
    <FormProvider {...form}>
      <EducationSystemCombobox
        name="educationSystemId"
        label="Education system"
        systems={systems}
      />
      <div data-testid="form-value">{educationSystemId ?? ''}</div>
    </FormProvider>
  )
}

describe('EducationSystemCombobox', () => {
  it('renders label and input placeholder', () => {
    render(<TestWrapper />)

    expect(screen.getByText('Education system')).toBeInTheDocument()
    expect(screen.getByPlaceholderText('Select an education system')).toBeInTheDocument()
  })

  it('renders all education system options when opened', () => {
    render(<TestWrapper />)

    const trigger = screen.getByRole('button')
    fireEvent.click(trigger)

    expect(screen.getByText('International Baccalaureate')).toBeInTheDocument()
    expect(screen.getByText('American Curriculum')).toBeInTheDocument()
    expect(screen.getByText('British Curriculum')).toBeInTheDocument()
  })

  it('displays the label (not the id) in the input after selecting an option', () => {
    render(<TestWrapper />)

    const input = screen.getByPlaceholderText('Select an education system')
    const trigger = screen.getByRole('button')
    fireEvent.click(trigger)

    fireEvent.click(screen.getByText('International Baccalaureate'))

    expect(input).toHaveValue('International Baccalaureate')
    expect(input).not.toHaveValue('e1')
  })

  it('sets the form value to the selected education system id', () => {
    render(<TestWrapper value="" />)

    const trigger = screen.getByRole('button')
    fireEvent.click(trigger)

    fireEvent.click(screen.getByText('American Curriculum'))

    expect(screen.getByTestId('form-value')).toHaveTextContent('e2')
  })

  it('displays the saved label when form value is pre-populated', () => {
    render(<TestWrapper value="e3" />)

    const input = screen.getByPlaceholderText('Select an education system')

    expect(input).toHaveValue('British Curriculum')
  })
})
