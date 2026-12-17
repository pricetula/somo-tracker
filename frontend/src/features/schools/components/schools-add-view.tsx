"use client";

import { useRouter } from "next/navigation";
import { FormProvider, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useCreateSchool } from "@/features/schools";
import { CountryCombobox, useCountries } from "@/features/countries";
import { EducationSystemCombobox, useEducationSystems } from "@/features/education-systems";
import { schoolCreateSchema } from "@/features/schools/schemas/school.schema";
import type { SchoolCreateFormValues } from "@/features/schools/schemas/school.schema";
import { useToast } from "@/components/ui/use-toast";

type SchoolsAddViewProps = {
  exitHref: string;
  onExit?: () => void;
};

/**
 * Create school form shared by the full-page route and the intercepted dialog.
 * The container decides how exiting the form is handled.
 */
export default function SchoolsAddView({
  exitHref,
  onExit,
}: Readonly<SchoolsAddViewProps>) {
  const router = useRouter();
  const createSchool = useCreateSchool();
  const { toast } = useToast();

  const { data: countries, isPending: countriesPending } = useCountries();
  const { data: systems, isPending: systemsPending } = useEducationSystems();

  const handleExit = () => {
    if (onExit) {
      onExit();
      return;
    }

    router.push(exitHref);
  };

  const form = useForm<SchoolCreateFormValues>({
    resolver: zodResolver(schoolCreateSchema),
    defaultValues: {
      name: "",
      countryId: "",
      educationSystemId: "",
    },
    mode: "onChange",
  });

  const handleSubmit = async (values: SchoolCreateFormValues) => {
    try {
      await createSchool.mutateAsync({
        name: values.name,
        countryId: values.countryId || undefined,
        educationSystemId: values.educationSystemId || undefined,
      });
      toast({ title: "School created", description: values.name });
      handleExit();
    } catch {
      // The mutation exposes the request error below.
    }
  };

  return (
    <FormProvider {...form}>
      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-4">
        <div className="space-y-2">
          <Label htmlFor="school_name">School name</Label>
          <Input
            id="school_name"
            placeholder="e.g. Lincoln High School"
            {...form.register("name")}
            disabled={createSchool.isPending}
          />
          {form.formState.errors.name && (
            <p className="text-sm text-destructive">
              {form.formState.errors.name.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <CountryCombobox
            name="countryId"
            label="Country"
            countries={countries ?? []}
            placeholder="Select a country"
            disabled={createSchool.isPending || countriesPending}
          />
          {form.formState.errors.countryId && (
            <p className="text-sm text-destructive">
              {form.formState.errors.countryId.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <EducationSystemCombobox
            name="educationSystemId"
            label="Education system"
            systems={systems ?? []}
            placeholder="Select an education system"
            disabled={createSchool.isPending || systemsPending}
          />
          {form.formState.errors.educationSystemId && (
            <p className="text-sm text-destructive">
              {form.formState.errors.educationSystemId.message}
            </p>
          )}
        </div>

        {createSchool.error && (
          <p className="text-sm text-destructive">
            {createSchool.error.message}
          </p>
        )}

        <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
          <Button
            type="button"
            variant="outline"
            onClick={handleExit}
            disabled={createSchool.isPending}
          >
            Cancel
          </Button>
          <Button
            type="submit"
            disabled={createSchool.isPending}
          >
            {createSchool.isPending ? "Creating…" : "Create school"}
          </Button>
        </div>
      </form>
    </FormProvider>
  );
}
