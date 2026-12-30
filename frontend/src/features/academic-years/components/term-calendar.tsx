"use client";

import { DayPicker } from "react-day-picker";
import {
  format,
  parseISO,
  isWithinInterval,
  isSameDay,
  isBefore,
  isAfter,
  addDays,
} from "date-fns";
import type { DateRange } from "react-day-picker";
import { cn } from "cn";
import { Button } from "@/components/ui/button";

interface TermCalendarProps {
  yearStart: string | null;
  yearEnd: string | null;
  blockedRanges: { start: string; end: string; label: string }[];
  selectedRange: { from: Date; to: Date } | null;
  onRangeChange: (range: { from: Date | null; to: Date | null } | null) => void;
  month: Date;
  onMonthChange: (month: Date) => void;
}

/**
 * Calendar for selecting term ranges within academic year bounds.
 *
 * Days outside the year bounds or inside confirmed terms are disabled.
 * Users click a start day, then an end day to pick a range.
 */
export function TermCalendar({
  yearStart,
  yearEnd,
  blockedRanges,
  selectedRange,
  onRangeChange,
  month,
  onMonthChange,
}: Readonly<TermCalendarProps>) {
  const startDate = yearStart ? parseISO(yearStart) : undefined;
  const endDate = yearEnd ? parseISO(yearEnd) : undefined;

  // Build a set of blocked date strings for O(1) lookup
  const blockedDays = new Map<string, string>();
  blockedRanges.forEach(({ start, end, label }) => {
    const startD = parseISO(start);
    const endD = parseISO(end);
    if (!startD || !endD) return;
    let d = new Date(startD);
    while (d <= endD) {
      blockedDays.set(format(d, "yyyy-MM-dd"), label);
      d = addDays(d, 1);
    }
  });

  const isDayDisabled = (day: Date): boolean => {
    if (!startDate || !endDate) return true;
    if (isBefore(day, startDate) || isAfter(day, endDate)) return true;
    return blockedDays.has(format(day, "yyyy-MM-dd"));
  };

  const isDayInSelectedRange = (day: Date): boolean => {
    if (!selectedRange) return false;
    return isWithinInterval(day, {
      start: selectedRange.from,
      end: selectedRange.to,
    });
  };

  const isDayRangeStart = (day: Date): boolean => {
    if (!selectedRange) return false;
    return isSameDay(day, selectedRange.from);
  };

  const isDayRangeEnd = (day: Date): boolean => {
    if (!selectedRange) return false;
    return isSameDay(day, selectedRange.to);
  };

  const handleSelect = (selection: DateRange | undefined): void => {
    if (!selection) {
      onRangeChange(null);
      return;
    }

    const { from, to } = selection;

    if (!from) {
      onRangeChange(null);
      return;
    }

    // If only a start date is selected (user clicked once)
    if (!to) {
      if (isDayDisabled(from)) {
        onRangeChange(null);
        return;
      }
      onRangeChange({ from, to: null });
      return;
    }

    // If a full range is selected (user clicked twice)
    if (isDayDisabled(from) || isDayDisabled(to)) {
      onRangeChange(null);
      return;
    }
    // Ensure from <= to
    if (isBefore(to, from)) {
      onRangeChange({ from: to, to: from });
    } else {
      onRangeChange({ from, to });
    }
  };

  return (
    <DayPicker
      mode="range"
      selected={
        selectedRange
          ? { from: selectedRange.from, to: selectedRange.to }
          : undefined
      }
      onSelect={handleSelect}
      month={month}
      onMonthChange={onMonthChange}
      disabled={isDayDisabled}
      classNames={{
        root: "p-1 text-xs/relaxed [&_[role='grid']]:min-w-[320px]",
      }}
    />
  );
}

export type { TermCalendarProps };
