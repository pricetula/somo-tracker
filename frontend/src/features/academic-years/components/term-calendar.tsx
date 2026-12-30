"use client";

import { DayPicker } from "react-day-picker";
import {
  format,
  parseISO,
  isBefore,
  isAfter,
  addDays,
} from "date-fns";
import type { DateRange, Matcher } from "react-day-picker";
import { cn } from "cn";

interface TermCalendarProps {
  yearStart: string | null;
  yearEnd: string | null;
  blockedRanges: { start: string; end: string; label: string }[];
  selected: { from: Date; to: Date } | null;
  onRangeConfirm: (range: { from: Date; to: Date }) => void;
}

/**
 * Calendar for selecting term ranges within academic year bounds.
 *
 * Based on shadcn's Calendar custom cell size pattern:
 * - One large calendar card with month/year dropdowns built in
 * - Click a start day, then an end day to pick a range
 * - Second click automatically confirms the term (onRangeConfirm)
 * - Blocked days (confirmed terms) are tinted and unselectable
 * - Term tags (T1, T2, etc.) are shown in the confirmed terms list below
 */
export function TermCalendar({
  yearStart,
  yearEnd,
  blockedRanges,
  selected,
  onRangeConfirm,
}: Readonly<TermCalendarProps>) {
  const startDate = yearStart ? parseISO(yearStart) : undefined;
  const endDate = yearEnd ? parseISO(yearEnd) : undefined;

  // Build a set of blocked date strings
  const blockedDays = new Set<string>();
  blockedRanges.forEach(({ start, end }) => {
    const startD = parseISO(start);
    const endD = parseISO(end);
    if (!startD || !endD) return;
    let d = new Date(startD);
    while (d <= endD) {
      blockedDays.add(format(d, "yyyy-MM-dd"));
      d = addDays(d, 1);
    }
  });

  const modifiers: Record<string, Matcher | Matcher[]> = {
    blocked: (day: Date) => {
      if (!startDate || !endDate) return false;
      if (isBefore(day, startDate) || isAfter(day, endDate)) return true;
      return blockedDays.has(format(day, "yyyy-MM-dd"));
    },
  };

  const isDayBlocked = (day: Date): boolean => {
    if (!startDate || !endDate) return false;
    if (isBefore(day, startDate) || isAfter(day, endDate)) return true;
    return blockedDays.has(format(day, "yyyy-MM-dd"));
  };

  const handleSelect = (selection: DateRange | undefined): void => {
    if (!selection?.from || !selection.to) return;

    const { from, to } = selection;

    if (isDayBlocked(from) || isDayBlocked(to)) return;

    // Ensure from <= to
    if (isBefore(to, from)) {
      onRangeConfirm({ from: to, to: from });
    } else {
      onRangeConfirm({ from, to });
    }
  };

  return (
    <DayPicker
      mode="range"
      selected={
        selected
          ? { from: selected.from, to: selected.to }
          : undefined
      }
      onSelect={handleSelect}
      defaultMonth={new Date()}
      modifiers={modifiers}
      modifiersClassNames={{
        blocked: "bg-muted/30 text-muted-foreground/40 cursor-not-allowed rounded-md",
      }}
      classNames={{
        root: "p-1 text-xs/relaxed [&_[role='grid']]:min-w-[320px]",
      }}
    />
  );
}

export type { TermCalendarProps };
