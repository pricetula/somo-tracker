import { describe, expect, it } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { FormProvider, useForm, useWatch } from 'react-hook-form'

import { CountryCombobox } from './country-combobox'
import type { Country } from '../types/countries'

const countries: Country[] = [
  { id: 'c1', name: 'Canada', code: 'CA' },
  { id: 'c2', name: 'United States', code: 'US' },
  { id: 'c3', name: 'Brazil', code: 'BR' },
]

function TestWrapper({ value }: { value?: string }) {
  const form = useForm({
    defaultValues: { countryId: value ?? '' },
  })
  const countryId = useWatch({ control: form.control, name: 'countryId' })

  return (
    <FormProvider {...form}>
      <CountryCombobox
        name="countryId"
        label="Country"
        countries={countries}
      />
      <div data-testid="form-value">{countryId ?? ''}</div>
    </FormProvider>
  )
}

describe('CountryCombobox', () => {
  it('renders label and input placeholder', () => {
    render(<TestWrapper />)

    expect(screen.getByText('Country')).toBeInTheDocument()
    expect(screen.getByPlaceholderText('Select a country')).toBeInTheDocument()
  })

  it('renders all country options when opened', () => {
    render(<TestWrapper />)

    const trigger = screen.getByRole('button')
    fireEvent.click(trigger)

    expect(screen.getByText('Canada')).toBeInTheDocument()
    expect(screen.getByText('United States')).toBeInTheDocument()
    expect(screen.getByText('Brazil')).toBeInTheDocument()
  })

  it('displays the label (not the id) in the input after selecting an option', () => {
    render(<TestWrapper />)

    const input = screen.getByPlaceholderText('Select a country')
    const trigger = screen.getByRole('button')
    fireEvent.click(trigger)

    fireEvent.click(screen.getByText('Canada'))

    expect(input).toHaveValue('Canada')
    expect(input).not.toHaveValue('c1')
  })

  it('sets the form value to the selected country id', () => {
    render(<TestWrapper value="" />)

    const trigger = screen.getByRole('button')
    fireEvent.click(trigger)

    fireEvent.click(screen.getByText('Canada'))

    expect(screen.getByTestId('form-value')).toHaveTextContent('c1')
  })

  it('displays the saved label when form value is pre-populated', () => {
    render(<TestWrapper value="c2" />)

    const input = screen.getByPlaceholderText('Select a country')

    expect(input).toHaveValue('United States')
  })
})
