"use client"

import * as React from "react"
import { DayPicker } from "react-day-picker"
import { cn } from "cn"
import { cva, type VariantProps } from "class-variance-authority"
import type {
  CalendarDay,
  DateRange,
  Matcher,
  Modifiers,
} from "react-day-picker"

const calendarVariants = cva(
  "p-1 text-xs/relaxed [&_[role='grid']]:min-w-[320px]",
  {
    variants: {
      variant: {
        default: "bg-background border border-border",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  }
)

type CalendarVariant = "default"

interface CalendarProps {
  variant?: CalendarVariant
  className?: string
  mode?: "single" | "multiple" | "range"
  selected?: Date | DateRange | undefined
  onSelect?: (
    selection: Date | DateRange | undefined,
    triggerDate?: Date,
    modifiers?: Modifiers,
    event?: React.MouseEvent | React.KeyboardEvent
  ) => void
  showOutsideDays?: boolean
  defaultMonth?: Date
  disabled?: (day: Date) => boolean
  modifiers?: Record<string, Matcher | Matcher[] | undefined>
  modifiersClassNames?: Record<string, string>
  numberOfMonths?: number
  captionLayout?: "dropdown" | "label" | "dropdown-months" | "dropdown-years"
  formatters?: {
    formatMonthDropdown?: (date: Date) => string
  }
}

function CalendarDayButton({
  day,
  modifiers,
  ...props
}: {
  day: CalendarDay
  modifiers: Modifiers
} & React.ButtonHTMLAttributes<HTMLButtonElement>) {
  return (
    <button
      {...props}
      className={cn(
        "flex h-9 w-9 items-center justify-center text-sm outline-none",
        "aria-selected:bg-primary aria-selected:text-primary-foreground",
        "data-[focused]:bg-accent data-[focused]:text-accent-foreground",
        "disabled:pointer-events-none disabled:opacity-50",
        "rounded-md",
        modifiers.blocked && "bg-muted/30 text-muted-foreground cursor-not-allowed",
        modifiers.outside && "text-muted-foreground/30",
        modifiers.today && "ring-1 ring-ring"
      )}
    >
      {props.children}
    </button>
  )
}

CalendarDayButton.displayName = "CalendarDayButton"

function Calendar({
  className,
  variant = "default",
  mode,
  selected,
  onSelect,
  showOutsideDays,
  defaultMonth,
  disabled,
  modifiers,
  modifiersClassNames,
  numberOfMonths,
  captionLayout,
  formatters,
  ...props
}: CalendarProps) {
  return (
    <DayPicker
      mode={mode as any}
      selected={selected as any}
      onSelect={onSelect as any}
      showOutsideDays={showOutsideDays as any}
      defaultMonth={defaultMonth as any}
      disabled={disabled as any}
      modifiers={modifiers as any}
      modifiersClassNames={modifiersClassNames as any}
      numberOfMonths={numberOfMonths as any}
      captionLayout={captionLayout as any}
      formatters={formatters as any}
      components={{
        DayButton: CalendarDayButton as any,
      }}
      className={cn(calendarVariants({ variant }), className)}
      {...props}
    />
  )
}

export { Calendar, CalendarDayButton, calendarVariants }
export type { CalendarProps }
