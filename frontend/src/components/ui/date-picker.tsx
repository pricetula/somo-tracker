"use client"

import * as React from "react"
import { Calendar as CalendarIcon } from "lucide-react"
import { format, parseISO } from "date-fns"
import { cn } from "cn"

import { Button } from "@/components/ui/button"
import { Calendar } from "@/components/ui/calendar"

interface DatePickerProps {
  value?: string | null
  onChange: (value: string | null) => void
  placeholder?: string
  className?: string
  disabled?: boolean
  id?: string
  label?: string
  required?: boolean
}

/**
 * Minimal, fully controlled date picker.
 *
 * The selected date is derived entirely from the `value` prop so the picker
 * stays in sync with form state. `open` is the only local state (UI chrome).
 */
export function DatePicker({
  value,
  onChange,
  placeholder = "Pick a date",
  className,
  disabled = false,
  id,
  label,
  required,
}: DatePickerProps) {
  const [open, setOpen] = React.useState(false)
  const generatedId = React.useId()
  const selected = value ? parseISO(value) : undefined

  const handleSelect = (date: Date) => {
    setOpen(false)
    onChange(format(date, "yyyy-MM-dd"))
  }

  return (
    <div className="relative inline-block" onClick={(e) => e.stopPropagation()}>
      {label && (
        <label
          className="block text-xs font-medium text-muted-foreground mb-1"
          htmlFor={id ?? `date-picker-${generatedId}`}
        >
          {label}{required && <span className="text-destructive"> *</span>}
        </label>
      )}
      <div className="relative">
        <Button
          type="button"
          variant="outline"
          className={cn(
            "w-full justify-start text-left font-normal text-xs/relaxed",
            disabled && "opacity-50 pointer-events-none",
            className
          )}
          onClick={(e) => {
            e.stopPropagation()
            if (!disabled) setOpen((prev) => !prev)
          }}
          disabled={disabled}
          aria-haspopup="dialog"
          aria-expanded={open}
        >
          <CalendarIcon className="mr-2 size-3.5" />
          {selected ? format(selected, "PPP") : <span>{placeholder}</span>}
        </Button>
      </div>

      {open && (
        <div
          role="dialog"
          aria-modal="true"
          aria-label="Select date"
          className="z-50 mt-1 w-80 rounded-md border border-border bg-background p-1 shadow-lg ring-1 ring-black/5 dark:border-input dark:bg-popover dark:text-popover-foreground"
          onClick={(e) => e.stopPropagation()}
        >
          <Calendar
            selected={selected as any}
            onSelect={handleSelect as any}
            showOutsideDays={false}
            defaultMonth={selected ?? new Date()}
          />
        </div>
      )}

      {/* Close on outside click */}
      {open && (
        <div
          className="fixed inset-0 z-40"
          onClick={() => setOpen(false)}
          onPointerDown={(e) => e.preventDefault()}
        />
      )}
    </div>
  )
}

export type { DatePickerProps }
