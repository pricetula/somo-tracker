"use client";

import { useRouter } from "next/navigation";
import { Controller, FormProvider, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { DatePicker } from "@/components/ui/date-picker";
import { useCreateAcademicTerm } from "@/features/academic-terms";
import { academicTermCreateSchema } from "@/features/academic-terms/schemas/academic-term.schema";
import type { AcademicTermCreateFormValues } from "@/features/academic-terms/schemas/academic-term.schema";
import { useToast } from "@/components/ui/use-toast";

type AcademicTermAddViewProps = {
  exitHref: string;
  onExit?: () => void;
};

/**
 * Create academic term form shared by the full-page route and the intercepted dialog.
 */
export default function AcademicTermAddView({
  exitHref,
  onExit,
}: Readonly<AcademicTermAddViewProps>) {
  const router = useRouter();
  const createAcademicTerm = useCreateAcademicTerm();
  const { toast } = useToast();

  const handleExit = () => {
    if (onExit) {
      onExit();
      return;
    }
    router.push(exitHref);
  };

  const form = useForm<AcademicTermCreateFormValues>({
    resolver: zodResolver(academicTermCreateSchema),
    defaultValues: {
      year_id: "",
      term_name: "",
      start_date: "",
      end_date: "",
      sort_order: 1,
    },
    mode: "onChange",
  });

  const handleSubmit = async (values: AcademicTermCreateFormValues) => {
    try {
      await createAcademicTerm.mutateAsync({
        year_id: values.year_id,
        term_name: values.term_name,
        start_date: values.start_date,
        end_date: values.end_date,
        sort_order: values.sort_order,
      });
      toast({
        title: "Academic term created",
        description: values.term_name,
      });
      handleExit();
    } catch {
      // The mutation exposes the request error below.
    }
  };

  return (
    <FormProvider {...form}>
      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-4">
        <div className="space-y-2">
          <Label htmlFor="year_id">Academic year</Label>
          <Input
            id="year_id"
            placeholder="Academic year ID"
            {...form.register("year_id")}
            disabled={createAcademicTerm.isPending}
          />
          {form.formState.errors.year_id && (
            <p className="text-sm text-destructive">
              {form.formState.errors.year_id.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Label htmlFor="term_name">Term name</Label>
          <Input
            id="term_name"
            placeholder="e.g. Term 1"
            {...form.register("term_name")}
            disabled={createAcademicTerm.isPending}
          />
          {form.formState.errors.term_name && (
            <p className="text-sm text-destructive">
              {form.formState.errors.term_name.message}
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
                disabled={createAcademicTerm.isPending}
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
                disabled={createAcademicTerm.isPending}
              />
            )}
          />
          {form.formState.errors.end_date && (
            <p className="text-sm text-destructive">
              {form.formState.errors.end_date.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Label htmlFor="sort_order">Sort order</Label>
          <Input
            id="sort_order"
            type="number"
            placeholder="e.g. 1"
            {...form.register("sort_order")}
            disabled={createAcademicTerm.isPending}
          />
          {form.formState.errors.sort_order && (
            <p className="text-sm text-destructive">
              {form.formState.errors.sort_order.message}
            </p>
          )}
        </div>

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
            disabled={createAcademicTerm.isPending}
          >
            Cancel
          </Button>
          <Button
            type="submit"
            disabled={createAcademicTerm.isPending}
          >
            {createAcademicTerm.isPending ? "Creating…" : "Create term"}
          </Button>
        </div>
      </form>
    </FormProvider>
  );
}
