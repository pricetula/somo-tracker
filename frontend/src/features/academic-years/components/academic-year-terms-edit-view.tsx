"use client";

import { useRouter } from "next/navigation";
import { useState, useCallback, useMemo } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import {
  format,
  parseISO,
  isBefore,
  isAfter,
  differenceInCalendarDays,
} from "date-fns";

import { Button } from "@/components/ui/button";
import { DatePicker } from "@/components/ui/date-picker";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Form,
  FormControl,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
import {
  useUpdateAcademicYear,
  useAcademicYear,
} from "@/features/academic-years/hooks/use-academic-years";
import {
  useUpdateAcademicTerm,
  useAcademicTerms,
} from "@/features/academic-terms/hooks/use-academic-terms";
import { academicYearTermsSchema } from "@/features/academic-years/schemas/academic-year-terms.schema";
import { TermCalendar } from "./term-calendar";
import { useToast } from "@/components/ui/use-toast";

interface TermDraft {
  term_name: string;
  start_date: string;
  end_date: string;
  id?: string;
}

interface AcademicYearTermsEditViewProps {
  yearId: string;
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

export default function AcademicYearTermsEditView({
  yearId,
  onExit,
}: Readonly<AcademicYearTermsEditViewProps>) {
  const router = useRouter();
  const { data: year, isLoading: yearLoading, error: yearError } =
    useAcademicYear(yearId);
  const {
    data: termsPage,
    isLoading: termsLoading,
  } = useAcademicTerms(yearId);
  const updateAcademicYear = useUpdateAcademicYear();
  const updateAcademicTerm = useUpdateAcademicTerm();
  const { toast } = useToast();

  const handleExit = () => {
    if (onExit) {
      onExit();
      return;
    }
    router.push("/academic-years");
  };

  const terms: TermDraft[] = useMemo(
    () =>
      (termsPage?.data ?? []).map((t) => ({
        id: t.id,
        term_name: t.term_name,
        start_date: t.start_date,
        end_date: t.end_date,
      })),
    [termsPage]
  );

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
      year_label: year?.year_label ?? "",
      start_date: year?.start_date ?? "",
      end_date: year?.end_date ?? "",
    },
    mode: "onChange",
  });

  const [termEdits, setTermEdits] = useState<Map<string, TermDraft>>(
    new Map(terms.map((t) => [t.id ?? "", { ...t }]))
  );
  const [month, setMonth] = useState<Date>(
    year ? parseISO(year.start_date) : new Date()
  );
  const [rangeState, setRangeState] = useState<{
    from: Date | null;
    to: Date | null;
  }>({ from: null, to: null });
  const [editingNameId, setEditingNameId] = useState<string | null>(null);
  const [termNameDraft, setTermNameDraft] = useState("");

  const blockedRanges = useMemo(
    () =>
      Array.from(termEdits.values()).map((term, index) => ({
        start: term.start_date,
        end: term.end_date,
        label: `T${index + 1}`,
      })),
    [termEdits]
  );

  const selectedRange = useMemo(
    () =>
      rangeState.from && rangeState.to
        ? { from: rangeState.from, to: rangeState.to }
        : null,
    [rangeState.from, rangeState.to]
  );

  const weeksBetween = useMemo(() => {
    if (!selectedRange) return 0;
    return Math.ceil(
      differenceInCalendarDays(selectedRange.to, selectedRange.from) / 7
    );
  }, [selectedRange]);

  const handleYearDateChange = useCallback(
    (field: "start_date" | "end_date") => (value: string | null) => {
      form.setValue(field, value ?? "");
      if (value) {
        setMonth(parseISO(value));
      }
    },
    [form]
  );

  const handleDayRangeChange = useCallback(
    (range: { from: Date | null; to: Date | null } | null) => {
      setRangeState({
        from: range?.from ?? null,
        to: range?.to ?? null,
      });
    },
    []
  );

  const confirmTerm = useCallback(() => {
    if (!selectedRange) return;
    const termName = `Term ${Array.from(termEdits.values()).length + 1}`;
    const newTerm: TermDraft = {
      term_name: termName,
      start_date: format(selectedRange.from, "yyyy-MM-dd"),
      end_date: format(selectedRange.to, "yyyy-MM-dd"),
    };
    setTermEdits((prev) => {
      const next = new Map(prev);
      next.set("", newTerm);
      return next;
    });
    setRangeState({ from: null, to: null });
  }, [selectedRange, termEdits]);

  const editTermRange = useCallback(
    (termId: string) => {
      const term = termEdits.get(termId);
      if (!term) return;
      setRangeState({
        from: parseISO(term.start_date),
        to: parseISO(term.end_date),
      });
      setTermEdits((prev) => {
        const next = new Map(prev);
        next.delete(termId);
        return next;
      });
    },
    [termEdits]
  );

  const removeTerm = useCallback((termId: string) => {
    setTermEdits((prev) => {
      const next = new Map(prev);
      next.delete(termId);
      return next;
    });
    setRangeState({ from: null, to: null });
  }, []);

  const startEditingName = useCallback((termId: string) => {
    const term = termEdits.get(termId);
    if (term) {
      setTermNameDraft(term.term_name);
      setEditingNameId(termId);
    }
  }, [termEdits]);

  const saveName = useCallback((termId: string) => {
    const trimmed = termNameDraft.trim();
    if (!trimmed) return;
    setTermEdits((prev) => {
      const next = new Map(prev);
      const term = next.get(termId);
      if (term) {
        next.set(termId, { ...term, term_name: trimmed });
      }
      return next;
    });
    setEditingNameId(null);
    setTermNameDraft("");
  }, [termNameDraft]);

  const clearRange = useCallback(() => {
    setRangeState({ from: null, to: null });
  }, []);

  // Early return after all hooks
  if (yearLoading || termsLoading || yearError || !year) {
    return null;
  }

  const values = form.getValues();
  const yearStart = parseISO(values.start_date);
  const yearEnd = parseISO(values.end_date);

  const canSave =
    form.formState.isValid &&
    !updateAcademicYear.isPending &&
    !updateAcademicTerm.isPending;

  const handleSubmit = async (values: {
    year_label: string;
    start_date: string;
    end_date: string;
  }) => {
    try {
      await updateAcademicYear.mutateAsync({
        id: yearId,
        year_label: values.year_label,
        start_date: values.start_date,
        end_date: values.end_date,
      });

      const termList = Array.from(termEdits.values());

      await Promise.all(
        termList.map((term, index) =>
          updateAcademicTerm.mutateAsync({
            id: term.id ?? "",
            year_id: yearId,
            term_name: term.term_name,
            start_date: term.start_date,
            end_date: term.end_date,
            sort_order: index + 1,
          })
        )
      );

      toast({ title: "Academic year updated", description: values.year_label });
      handleExit();
    } catch {
      // Errors surfaced by mutation error fields
    }
  };

  const isDayDisabled = (day: Date) => {
    if (isBefore(day, yearStart) || isAfter(day, yearEnd)) return true;
    return blockedRanges.some(
      (r) =>
        !isBefore(day, parseISO(r.start)) && !isAfter(day, parseISO(r.end))
    );
  };

  const termList = Array.from(termEdits.values());

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-6">
        <header className="space-y-1">
          <h1 className="text-2xl font-semibold">Edit academic year</h1>
          <p className="text-muted-foreground">
            Update the year bounds and terms.
          </p>
        </header>

        <FormItem>
          <FormLabel>Year label</FormLabel>
          <FormControl>
            <Input
              id="year_label"
              placeholder="e.g. 2027"
              disabled={updateAcademicYear.isPending}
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
                value={(values.start_date ?? null)}
                onChange={handleYearDateChange("start_date")}
                disabled={updateAcademicYear.isPending}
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
                value={(values.end_date ?? null)}
                onChange={handleYearDateChange("end_date")}
                disabled={updateAcademicYear.isPending}
              />
            </FormControl>
            {form.formState.errors.end_date && (
              <FormMessage>
                {form.formState.errors.end_date.message}
              </FormMessage>
            )}
          </FormItem>
        </div>

        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div>
            <Label>Select term range</Label>
            <p className="text-xs text-muted-foreground">
              Click a start day, then an end day.
            </p>
          </div>
          <div className="flex items-center gap-2">
            <Button
              variant="outline"
              size="sm"
              onClick={() => {
                setMonth(
                  new Date(month.getFullYear(), month.getMonth() - 1, 1)
                );
              }}
            >
              <svg
                width="16"
                height="16"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
              >
                <polyline points="15 18 9 12 15 6" />
              </svg>
            </Button>
            <select
              value={month.getMonth()}
              onChange={(e) =>
                setMonth(
                  new Date(
                    month.getFullYear(),
                    Number(e.target.value),
                    1
                  )
                )}
              className="border border-input rounded-md px-2 py-1.5 text-xs bg-background"
            >
              {[0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11].map((m) => (
                <option key={m} value={m}>
                  {[
                    "Jan",
                    "Feb",
                    "Mar",
                    "Apr",
                    "May",
                    "Jun",
                    "Jul",
                    "Aug",
                    "Sep",
                    "Oct",
                    "Nov",
                    "Dec",
                  ][m]}
                </option>
              ))}
            </select>
            <select
              value={month.getFullYear()}
              onChange={(e) =>
                setMonth(
                  new Date(
                    Number(e.target.value),
                    month.getMonth(),
                    1
                  )
                )}
              className="border border-input rounded-md px-2 py-1.5 text-xs bg-background"
            >
              {[...Array(11).keys()]
                .map((i) => new Date().getFullYear() - 5 + i)
                .map((y) => (
                  <option key={y} value={y}>
                    {y}
                  </option>
                ))}
            </select>
            <Button
              variant="outline"
              size="sm"
              onClick={() => {
                setMonth(
                  new Date(month.getFullYear(), month.getMonth() + 1, 1)
                );
              }}
            >
              <svg
                width="16"
                height="16"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
              >
                <polyline points="9 18 15 12 9 6" />
              </svg>
            </Button>
          </div>
        </div>

        <div className="rounded-md border border-input p-1">
          <TermCalendar
            yearStart={year.start_date}
            yearEnd={year.end_date}
            blockedRanges={blockedRanges}
            selectedRange={selectedRange}
            onRangeChange={handleDayRangeChange}
            month={month}
            onMonthChange={setMonth}
          />
        </div>

        {selectedRange && (
          <div className="mt-4 flex flex-col gap-2">
            <div className="flex items-center justify-between">
              <span className="text-sm font-medium">
                {format(selectedRange.from, "MMM d")} –
                {format(selectedRange.to, "MMM d, yyyy")} ·
                {weeksBetween} week{weeksBetween !== 1 ? "s" : ""}
              </span>
              <div className="flex gap-2">
                <Button variant="outline" size="sm" onClick={clearRange}>
                  Clear
                </Button>
                <Button size="sm" onClick={confirmTerm}>
                  Confirm Term
                </Button>
              </div>
            </div>
          </div>
        )}

        <div className="mt-6">
          <h2 className="text-sm font-semibold mb-3">Terms</h2>
          {termList.length === 0 ? (
            <p className="text-xs text-muted-foreground">
              No terms defined yet. Select a range on the calendar above.
            </p>
          ) : (
            <div className="space-y-2">
              {termList.map((term, index) => {
                const color = TERM_COLORS[index % TERM_COLORS.length];
                const start = parseISO(term.start_date);
                const end = parseISO(term.end_date);
                const weeks = Math.ceil(
                  differenceInCalendarDays(end, start) / 7
                );
                const termId = term.id ?? "";
                const isEditingName = editingNameId === termId;
                return (
                  <div
                    key={termId || index}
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
                            onChange={(e) => setTermNameDraft(e.target.value)}
                            onBlur={() => saveName(termId)}
                            onKeyDown={(e) => {
                              if (e.key === "Enter") {
                                e.preventDefault();
                                saveName(termId);
                              }
                              if (e.key === "Escape") {
                                setEditingNameId(null);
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
                              onClick={() => startEditingName(termId)}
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
                        onClick={() => editTermRange(termId)}
                      >
                        Edit
                      </Button>
                      <Button
                        variant="destructive"
                        size="sm"
                        onClick={() => removeTerm(termId)}
                      >
                        Remove
                      </Button>
                    </div>
                  </div>
                );
              })}
            </div>
          )}

          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => {
              setRangeState({ from: null, to: null });
            }}
          >
            + Add term
          </Button>
        </div>

        {updateAcademicYear.error && (
          <p className="text-sm text-destructive">
            {updateAcademicYear.error.message}
          </p>
        )}
        {updateAcademicTerm.error && (
          <p className="text-sm text-destructive">
            {updateAcademicTerm.error.message}
          </p>
        )}

        <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
          <Button
            type="button"
            variant="outline"
            onClick={handleExit}
            disabled={updateAcademicYear.isPending}
          >
            Cancel
          </Button>
          <Button
            type="submit"
            disabled={!canSave}
          >
            {updateAcademicYear.isPending || updateAcademicTerm.isPending
              ? "Saving…"
              : "Save changes"}
          </Button>
        </div>
      </form>
    </Form>
  );
}
