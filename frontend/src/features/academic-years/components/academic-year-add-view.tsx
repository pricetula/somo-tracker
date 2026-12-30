"use client";

import { useRouter } from "next/navigation";
import { useController, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";

import { Button } from "@/components/ui/button";
import { DatePicker } from "@/components/ui/date-picker";
import { Input } from "@/components/ui/input";
import {
  Form,
  FormControl,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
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
 *
 * Uses react-hook-form + zod for state and validation. Each field is bound
 * with `useController` so the date picker stays fully controlled by form
 * state (no duplicated internal date logic).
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

  const yearLabel = useController({
    control: form.control,
    name: "year_label",
  });
  const startDate = useController({
    control: form.control,
    name: "start_date",
  });
  const endDate = useController({
    control: form.control,
    name: "end_date",
  });

  const handleSubmit = async (values: AcademicYearCreateFormValues) => {
    try {
      await createAcademicYear.mutateAsync(values);
      toast({ title: "Academic year created", description: values.year_label });
      handleExit();
    } catch {
      // The mutation exposes the request error below.
    }
  };

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-6">
        <FormItem>
          <FormLabel>Year label</FormLabel>
          <FormControl>
            <Input
              id="year_label"
              placeholder="e.g. 2025-2026"
              disabled={createAcademicYear.isPending}
              {...yearLabel.field}
            />
          </FormControl>
          {yearLabel.fieldState.error && (
            <FormMessage>{yearLabel.fieldState.error.message}</FormMessage>
          )}
        </FormItem>

        <FormItem>
          <FormLabel>Start date</FormLabel>
          <FormControl>
            <DatePicker
              id="start_date"
              value={startDate.field.value ?? null}
              onChange={startDate.field.onChange}
              disabled={createAcademicYear.isPending}
            />
          </FormControl>
          {startDate.fieldState.error && (
            <FormMessage>{startDate.fieldState.error.message}</FormMessage>
          )}
        </FormItem>

        <FormItem>
          <FormLabel>End date</FormLabel>
          <FormControl>
            <DatePicker
              id="end_date"
              value={endDate.field.value ?? null}
              onChange={endDate.field.onChange}
              disabled={createAcademicYear.isPending}
            />
          </FormControl>
          {endDate.fieldState.error && (
            <FormMessage>{endDate.fieldState.error.message}</FormMessage>
          )}
        </FormItem>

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
    </Form>
  );
}
