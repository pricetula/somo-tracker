"use client";

import { useRouter } from "next/navigation";
import { Controller, FormProvider, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { DatePicker } from "@/components/ui/date-picker";
import { useCreateAcademicYear } from "@/features/academic-years";
import { academicYearCreateSchema } from "@/features/academic-years/schemas/academic-year.schema";
import type { AcademicYearCreateFormValues } from "@/features/academic-years/schemas/academic-year.schema";
import { useToast } from "@/components/ui/use-toast";

type AcademicYearAddViewProps = {
  exitHref: string;
  onExit?: () => void;
};

/**
 * Create academic year form shared by the full-page route and the intercepted dialog.
 */
export default function AcademicYearAddView({
  exitHref,
  onExit,
}: Readonly<AcademicYearAddViewProps>) {
  const router = useRouter();
  const createAcademicYear = useCreateAcademicYear();
  const { toast } = useToast();

  const handleExit = () => {
    if (onExit) {
      onExit();
      return;
    }
    router.push(exitHref);
  };

  const form = useForm<AcademicYearCreateFormValues>({
    resolver: zodResolver(academicYearCreateSchema),
    defaultValues: {
      year_label: "",
      start_date: "",
      end_date: "",
    },
    mode: "onChange",
  });

  const handleSubmit = async (values: AcademicYearCreateFormValues) => {
    try {
      await createAcademicYear.mutateAsync({
        year_label: values.year_label,
        start_date: values.start_date,
        end_date: values.end_date,
      });
      toast({ title: "Academic year created", description: values.year_label });
      handleExit();
    } catch {
      // The mutation exposes the request error below.
    }
  };

  return (
    <FormProvider {...form}>
      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-4">
        <div className="space-y-2">
          <Label htmlFor="year_label">Year label</Label>
          <Input
            id="year_label"
            placeholder="e.g. 2025-2026"
            {...form.register("year_label")}
            disabled={createAcademicYear.isPending}
          />
          {form.formState.errors.year_label && (
            <p className="text-sm text-destructive">
              {form.formState.errors.year_label.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Controller
            control={form.control}
            name="start_date"
            render={({ field }) => (
              <DatePicker
                label="Start date"
                required
                value={field.value ?? null}
                onChange={field.onChange}
                disabled={createAcademicYear.isPending}
              />
            )}
          />
          {form.formState.errors.start_date && (
            <p className="text-sm text-destructive">
              {form.formState.errors.start_date.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Controller
            control={form.control}
            name="end_date"
            render={({ field }) => (
              <DatePicker
                label="End date"
                required
                value={field.value ?? null}
                onChange={field.onChange}
                disabled={createAcademicYear.isPending}
              />
            )}
          />
          {form.formState.errors.end_date && (
            <p className="text-sm text-destructive">
              {form.formState.errors.end_date.message}
            </p>
          )}
        </div>

        {createAcademicYear.error && (
          <p className="text-sm text-destructive">
            {createAcademicYear.error.message}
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
            disabled={createAcademicYear.isPending}
          >
            {createAcademicYear.isPending ? "Creating…" : "Create year"}
          </Button>
        </div>
      </form>
    </FormProvider>
  );
}
