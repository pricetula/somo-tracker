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
import {
  useUpdateAcademicYear,
  useAcademicYear,
} from "@/features/academic-years/hooks/use-academic-years";
import {
  useUpdateAcademicTerm,
  useAcademicTerms,
} from "@/features/academic-terms/hooks/use-academic-terms";
import { academicYearTermsSchema } from "@/features/academic-years/schemas/academic-year-terms.schema";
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
  const [editingNameId, setEditingNameId] = useState<string | null>(null);
  const [termNameDraft, setTermNameDraft] = useState("");

  const values = form.getValues();
  const yearStart = parseISO(values.start_date);
  const yearEnd = parseISO(values.end_date);

  const handleYearDateChange = useCallback(
    (field: "start_date" | "end_date") => (value: string | null) => {
      form.setValue(field, value ?? "");
    },
    [form]
  );

  const blockedRanges = useMemo(
    () =>
      Array.from(termEdits.values()).map((term, index) => ({
        start: term.start_date,
        end: term.end_date,
        label: `T${index + 1}`,
      })),
    [termEdits]
  );

  const blockedDays = useMemo(() => {
    const days = new Set<string>();
    const yStart = year ? new Date(year.start_date) : new Date();
    const yEnd = year ? new Date(year.end_date) : new Date();
    let d = new Date(yStart);
    d.setDate(d.getDate() - 1);
    while (d < yStart) {
      days.add(format(d, "yyyy-MM-dd"));
      d = new Date(d);
      d.setDate(d.getDate() + 1);
    }
    d = new Date(yEnd);
    d.setDate(d.getDate() + 1);
    while (d > yEnd) {
      days.add(format(d, "yyyy-MM-dd"));
      d = new Date(d);
      d.setDate(d.getDate() - 1);
    }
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
  }, [year, blockedRanges]);

  const handleRangeSelect = useCallback(
    (selection: DateRange | undefined) => {
      if (!selection?.from || !selection.to) return;

      const { from, to } = selection;

      if (
        blockedDays.has(format(from, "yyyy-MM-dd")) ||
        blockedDays.has(format(to, "yyyy-MM-dd"))
      ) {
        return;
      }

      const termName = `Term ${Array.from(termEdits.values()).length + 1}`;
      const newTerm: TermDraft = {
        term_name: termName,
        start_date: format(from, "yyyy-MM-dd"),
        end_date: format(to, "yyyy-MM-dd"),
      };
      setTermEdits((prev) => {
        const next = new Map(prev);
        next.set("", newTerm);
        return next;
      });
    },
    [termEdits, blockedDays]
  );

  const editTermRange = useCallback(
    (termId: string) => {
      const term = termEdits.get(termId);
      if (!term) return;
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

  const canSave =
    form.formState.isValid &&
    !updateAcademicYear.isPending &&
    !updateAcademicTerm.isPending;

  const isDayBlocked = useCallback(
    (day: Date) => {
      return blockedDays.has(format(day, "yyyy-MM-dd"));
    },
    [blockedDays]
  );

  if (yearLoading || termsLoading || yearError || !year) {
    return null;
  }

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
            onClick={() => {}}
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
