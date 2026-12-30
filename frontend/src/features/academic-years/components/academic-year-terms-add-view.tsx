"use client";

import { useRouter } from "next/navigation";
import { useState, useCallback, useMemo } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { format, parseISO, differenceInCalendarDays } from "date-fns";
import type { DateRange } from "react-day-picker";

import { Button } from "@/components/ui/button";
import { DatePicker } from "@/components/ui/date-picker";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Card, CardContent } from "@/components/ui/card";
import { Calendar } from "@/components/ui/calendar";
import {
  Form,
  FormControl,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
import { useCreateAcademicYear } from "@/features/academic-years";
import { useCreateAcademicTerm } from "@/features/academic-terms";
import { academicYearTermsSchema } from "@/features/academic-years/schemas/academic-year-terms.schema";
import { useToast } from "@/components/ui/use-toast";

interface TermDraft {
  term_name: string;
  start_date: string;
  end_date: string;
}

interface AcademicYearTermsAddViewProps {
  exitHref: string;
  onExit?: () => void;
}

const TERM_COLORS = [
  "#3b82f6", // blue
  "#8b5cf6", // violet
  "#ef4444", // red
  "#10b981", // emerald
  "#f59e0b", // amber
  "#ec4899", // pink
];

export default function AcademicYearTermsAddView({
  exitHref,
  onExit,
}: Readonly<AcademicYearTermsAddViewProps>) {
  const router = useRouter();
  const createAcademicYear = useCreateAcademicYear();
  const createAcademicTerm = useCreateAcademicTerm();
  const { toast } = useToast();

  const handleExit = () => {
    if (onExit) {
      onExit();
      return;
    }
    router.push(exitHref);
  };

  const form = useForm<{
    year_label: string;
    start_date: string;
    end_date: string;
  }>({
    resolver: zodResolver(
      academicYearTermsSchema.pick({
        year_label: true,
        start_date: true,
        end_date: true,
      })
    ),
    defaultValues: {
      year_label: "",
      start_date: "",
      end_date: "",
    },
    mode: "onChange",
  });

  const [terms, setTerms] = useState<TermDraft[]>([]);
  const [editingNameIndex, setEditingNameIndex] = useState<number | null>(null);
  const [termNameDraft, setTermNameDraft] = useState("");

  const values = form.getValues();
  const startDateValue = values.start_date;
  const endDateValue = values.end_date;

  const yearStart = startDateValue ? parseISO(startDateValue) : null;
  const yearEnd = endDateValue ? parseISO(endDateValue) : null;

  const blockedRanges = useMemo(
    () =>
      terms.map((term, index) => ({
        start: term.start_date,
        end: term.end_date,
        label: `T${index + 1}`,
      })),
    [terms]
  );

  // Build the set of blocked dates for the calendar
  const blockedDays = useMemo(() => {
    const days = new Set<string>();
    if (!yearStart || !yearEnd) return days;
    // Days outside year bounds are blocked
    let d = new Date(yearStart);
    d.setDate(d.getDate() - 1); // day before start
    while (d < yearStart) {
      days.add(format(d, "yyyy-MM-dd"));
      d = new Date(d);
      d.setDate(d.getDate() + 1);
    }
    d = new Date(yearEnd);
    d.setDate(d.getDate() + 1); // day after end
    while (d > yearEnd) {
      days.add(format(d, "yyyy-MM-dd"));
      d = new Date(d);
      d.setDate(d.getDate() - 1);
    }
    // Confirmed term ranges are blocked
    blockedRanges.forEach(({ start, end }) => {
      let day = new Date(start);
      const endD = new Date(end);
      while (day <= endD) {
        days.add(format(day, "yyyy-MM-dd"));
        day = new Date(day);
        day.setDate(day.getDate() + 1);
      }
    });
    return days;
  }, [yearStart, yearEnd, blockedRanges]);

  const handleYearDateChange = useCallback(
    (field: "start_date" | "end_date") => (value: string | null) => {
      form.setValue(field, value ?? "");
    },
    [form]
  );

  /**
   * Called automatically when the user picks a range (second click).
   * Adds the term to the list.
   */
  const handleRangeSelect = useCallback(
    (selection: DateRange | undefined) => {
      if (!selection?.from || !selection.to) return;

      const { from, to } = selection;

      // Don't allow selecting blocked days
      if (
        blockedDays.has(format(from, "yyyy-MM-dd")) ||
        blockedDays.has(format(to, "yyyy-MM-dd"))
      ) {
        return;
      }

      const termName = `Term ${terms.length + 1}`;
      setTerms([
        ...terms,
        {
          term_name: termName,
          start_date: format(from, "yyyy-MM-dd"),
          end_date: format(to, "yyyy-MM-dd"),
        },
      ]);
    },
    [terms, blockedDays]
  );

  const editTerm = useCallback(
    (index: number) => {
      const term = terms[index];
      setTerms(terms.filter((_, i) => i !== index));
    },
    [terms]
  );

  const removeTerm = useCallback((index: number) => {
    setTerms(terms.filter((_, i) => i !== index));
    if (editingNameIndex === index) {
      setEditingNameIndex(null);
      setTermNameDraft("");
    }
  }, [terms, editingNameIndex]);

  const startEditingName = useCallback((index: number) => {
    setTermNameDraft(terms[index].term_name);
    setEditingNameIndex(index);
  }, [terms]);

  const saveName = useCallback((index: number) => {
    const trimmed = termNameDraft.trim();
    if (!trimmed) return;
    setTerms(
      terms.map((t, i) =>
        i === index ? { ...t, term_name: trimmed } : t
      ),
    );
    setEditingNameIndex(null);
    setTermNameDraft("");
  }, [termNameDraft, terms]);

  const canSave =
    form.formState.isValid &&
    terms.length > 0 &&
    !createAcademicYear.isPending &&
    !createAcademicTerm.isPending;

  const handleSubmit = async (values: {
    year_label: string;
    start_date: string;
    end_date: string;
  }) => {
    try {
      const year = await createAcademicYear.mutateAsync({
        year_label: values.year_label,
        start_date: values.start_date,
        end_date: values.end_date,
      });

      const yearId = year.id;

      await Promise.all(
        terms.map((term, index) =>
          createAcademicTerm.mutateAsync({
            year_id: yearId,
            term_name: term.term_name,
            start_date: term.start_date,
            end_date: term.end_date,
            sort_order: index + 1,
          })
        )
      );

      toast({ title: "Academic year created", description: values.year_label });
      handleExit();
    } catch {
      // Mutation errors are surfaced by the error fields below.
    }
  };

  const isDayBlocked = useCallback(
    (day: Date) => {
      return blockedDays.has(format(day, "yyyy-MM-dd"));
    },
    [blockedDays]
  );

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-6">
        <header className="space-y-1">
          <h1 className="text-2xl font-semibold">Create academic year</h1>
          <p className="text-muted-foreground">
            Set the year bounds, then pick term ranges on the calendar.
          </p>
        </header>

        <FormItem>
          <FormLabel>Year label</FormLabel>
          <FormControl>
            <Input
              id="year_label"
              placeholder="e.g. 2027"
              disabled={createAcademicYear.isPending}
              {...form.register("year_label")}
            />
          </FormControl>
          {form.formState.errors.year_label && (
            <FormMessage>
              {form.formState.errors.year_label.message}
            </FormMessage>
          )}
        </FormItem>

        <div className="grid gap-4 md:grid-cols-2">
          <FormItem>
            <FormLabel>Year start date</FormLabel>
            <FormControl>
              <DatePicker
                id="start_date"
                label="Start date"
                value={(startDateValue ?? null)}
                onChange={handleYearDateChange("start_date")}
                disabled={createAcademicYear.isPending}
              />
            </FormControl>
            {form.formState.errors.start_date && (
              <FormMessage>
                {form.formState.errors.start_date.message}
              </FormMessage>
            )}
          </FormItem>

          <FormItem>
            <FormLabel>Year end date</FormLabel>
            <FormControl>
              <DatePicker
                id="end_date"
                label="End date"
                value={(endDateValue ?? null)}
                onChange={handleYearDateChange("end_date")}
                disabled={createAcademicYear.isPending}
              />
            </FormControl>
            {form.formState.errors.end_date && (
              <FormMessage>
                {form.formState.errors.end_date.message}
              </FormMessage>
            )}
          </FormItem>
        </div>

        {!yearStart || !yearEnd ? (
          <div className="rounded-md border border-input bg-muted/50 p-4 text-sm text-muted-foreground">
            Pick the year start and end dates above to enable the calendar.
          </div>
        ) : (
          <>
            <Card>
              <CardContent className="p-0">
                <Calendar
                  mode="range"
                  captionLayout="dropdown"
                  formatters={{
                    formatMonthDropdown: (date) =>
                      date.toLocaleString("default", { month: "long" }),
                  }}
                  disabled={isDayBlocked}
                  onSelect={handleRangeSelect as any}
                  className="[--cell-size:--spacing(10)] md:[--cell-size:--spacing(12)]"
                />
              </CardContent>
            </Card>

            <div className="mt-6">
              <h2 className="text-sm font-semibold mb-3">Confirmed terms</h2>
              {terms.length === 0 ? (
                <p className="text-xs text-muted-foreground">
                  No terms confirmed yet. Select a range on the calendar above.
                </p>
              ) : (
                <div className="space-y-2">
                  {terms.map((term, index) => {
                    const color = TERM_COLORS[index % TERM_COLORS.length];
                    const start = parseISO(term.start_date);
                    const end = parseISO(term.end_date);
                    const weeks = Math.ceil(
                      differenceInCalendarDays(end, start) / 7
                    );
                    const isEditingName = editingNameIndex === index;
                    return (
                      <div
                        key={index}
                        className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 p-3 rounded-md border border-input bg-muted/50"
                      >
                        <div className="flex items-center gap-3">
                          <span
                            className="text-xs font-bold rounded px-2 py-0.5"
                            style={{ backgroundColor: color, color: "white" }}
                          >
                            T{index + 1}
                          </span>
                          <div className="flex flex-col gap-1">
                            {isEditingName ? (
                              <Input
                                value={termNameDraft}
                                onChange={(e) =>
                                  setTermNameDraft(e.target.value)
                                }
                                onBlur={() => saveName(index)}
                                onKeyDown={(e) => {
                                  if (e.key === "Enter") {
                                    e.preventDefault();
                                    saveName(index);
                                  }
                                  if (e.key === "Escape") {
                                    setEditingNameIndex(null);
                                    setTermNameDraft("");
                                  }
                                }}
                                className="text-sm w-32"
                                autoFocus
                              />
                            ) : (
                              <div className="flex items-center gap-2">
                                <span className="text-sm font-medium">
                                  {term.term_name}
                                </span>
                                <Button
                                  variant="ghost"
                                  size="sm"
                                  onClick={() => startEditingName(index)}
                                >
                                  <svg
                                    width="14"
                                    height="14"
                                    viewBox="0 0 24 24"
                                    fill="none"
                                    stroke="currentColor"
                                    strokeWidth="2"
                                    strokeLinecap="round"
                                    strokeLinejoin="round"
                                  >
                                    <path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7" />
                                    <path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z" />
                                  </svg>
                                </Button>
                              </div>
                            )}
                            <p className="text-xs text-muted-foreground">
                              {format(start, "MMM d")} –
                              {format(end, "MMM d, yyyy")} ·
                              {weeks} week{weeks !== 1 ? "s" : ""}
                            </p>
                          </div>
                        </div>
                        <div className="flex gap-2 sm:flex-row">
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => editTerm(index)}
                          >
                            Edit
                          </Button>
                          <Button
                            variant="destructive"
                            size="sm"
                            onClick={() => removeTerm(index)}
                          >
                            Remove
                          </Button>
                        </div>
                      </div>
                    );
                  })}
                </div>
              )}
            </div>
          </>
        )}

        {createAcademicYear.error && (
          <p className="text-sm text-destructive">
            {createAcademicYear.error.message}
          </p>
        )}
        {createAcademicTerm.error && (
          <p className="text-sm text-destructive">
            {createAcademicTerm.error.message}
          </p>
        )}

        <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
          <Button
            type="button"
            variant="outline"
            onClick={handleExit}
            disabled={createAcademicYear.isPending}
          >
            Cancel
          </Button>
          <Button
            type="submit"
            disabled={!canSave}
          >
            {createAcademicYear.isPending || createAcademicTerm.isPending
              ? "Creating…"
              : "Save academic year"}
          </Button>
        </div>
      </form>
    </Form>
  );
}
