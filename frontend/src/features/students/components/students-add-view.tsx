"use client";

import { useRouter } from "next/navigation";
import { FormProvider, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useCreateStudent } from "@/features/students";
import { studentCreateSchema } from "@/features/students/schemas/student.schema";
import type { StudentCreateFormValues } from "@/features/students/schemas/student.schema";
import { useToast } from "@/components/ui/use-toast";

type StudentsAddViewProps = {
  exitHref: string;
  onExit?: () => void;
};

/**
 * Create student form shared by the full-page route and the intercepted dialog.
 * The container decides how exiting the form is handled.
 */
export default function StudentsAddView({
  exitHref,
  onExit,
}: Readonly<StudentsAddViewProps>) {
  const router = useRouter();
  const createStudent = useCreateStudent();
  const { toast } = useToast();

  const handleExit = () => {
    if (onExit) {
      onExit();
      return;
    }

    router.push(exitHref);
  };

  const form = useForm<StudentCreateFormValues>({
    resolver: zodResolver(studentCreateSchema),
    defaultValues: {
      admission_number: "",
      full_name: "",
      date_of_birth: "",
    },
    mode: "onChange",
  });

  const handleSubmit = async (values: StudentCreateFormValues) => {
    try {
      await createStudent.mutateAsync({
        admission_number: values.admission_number,
        full_name: values.full_name,
        date_of_birth: values.date_of_birth || undefined,
      });
      toast({ title: "Student created", description: values.full_name });
      handleExit();
    } catch {
      // The mutation exposes the request error below.
    }
  };

  return (
    <FormProvider {...form}>
      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-4">
        <div className="space-y-2">
          <Label htmlFor="admission_number">Admission number</Label>
          <Input
            id="admission_number"
            placeholder="e.g. ADM-001"
            {...form.register("admission_number")}
            disabled={createStudent.isPending}
          />
          {form.formState.errors.admission_number && (
            <p className="text-sm text-destructive">
              {form.formState.errors.admission_number.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Label htmlFor="full_name">Full name</Label>
          <Input
            id="full_name"
            placeholder="e.g. Jane Doe"
            {...form.register("full_name")}
            disabled={createStudent.isPending}
          />
          {form.formState.errors.full_name && (
            <p className="text-sm text-destructive">
              {form.formState.errors.full_name.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Label htmlFor="date_of_birth">Date of birth</Label>
          <Input
            id="date_of_birth"
            placeholder="YYYY-MM-DD"
            {...form.register("date_of_birth")}
            disabled={createStudent.isPending}
          />
          <p className="text-xs text-muted-foreground">
            Informational only — never used for grade placement.
          </p>
          {form.formState.errors.date_of_birth && (
            <p className="text-sm text-destructive">
              {form.formState.errors.date_of_birth.message}
            </p>
          )}
        </div>

        {createStudent.error && (
          <p className="text-sm text-destructive">
            {createStudent.error.message}
          </p>
        )}

        <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
          <Button
            type="button"
            variant="outline"
            onClick={handleExit}
            disabled={createStudent.isPending}
          >
            Cancel
          </Button>
          <Button
            type="submit"
            disabled={createStudent.isPending}
          >
            {createStudent.isPending ? "Creating…" : "Create student"}
          </Button>
        </div>
      </form>
    </FormProvider>
  );
}
