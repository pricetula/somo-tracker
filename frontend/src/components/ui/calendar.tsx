"use client"

import * as React from "react"
import { DayPicker } from "react-day-picker"
import { format } from "date-fns"
import { Calendar as CalendarIcon } from "lucide-react"
import { cn } from "cn"
import { cva, type VariantProps } from "class-variance-authority"

import { Button } from "@/components/ui/button"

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
  selected?: Date | undefined
  onSelect?: (date: Date) => void
  showOutsideDays?: boolean
  defaultMonth?: Date
  disabled?: (day: Date) => boolean
}

function Calendar({
  className,
  variant = "default",
  selected,
  onSelect,
  showOutsideDays,
  defaultMonth,
  disabled,
  ...props
}: CalendarProps) {
  return (
    <DayPicker
      selected={selected}
      onSelect={onSelect}
      showOutsideDays={showOutsideDays}
      defaultMonth={defaultMonth}
      disabled={disabled}
      className={cn(calendarVariants({ variant }), className)}
      {...props}
    />
  )
}

export { Calendar, calendarVariants }
export type { CalendarProps }
