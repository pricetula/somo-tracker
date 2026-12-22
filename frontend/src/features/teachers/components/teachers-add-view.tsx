"use client";

import { useRouter } from "next/navigation";
import { FormProvider, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useCreateTeacher } from "@/features/teachers";
import { teacherCreateSchema } from "@/features/teachers/schemas/teacher.schema";
import type { TeacherCreateFormValues } from "@/features/teachers/schemas/teacher.schema";
import { useToast } from "@/components/ui/use-toast";

type TeachersAddViewProps = {
  exitHref: string;
  onExit?: () => void;
};

export default function TeachersAddView({
  exitHref,
  onExit,
}: Readonly<TeachersAddViewProps>) {
  const router = useRouter();
  const createTeacher = useCreateTeacher();
  const { toast } = useToast();

  const handleExit = () => {
    if (onExit) {
      onExit();
      return;
    }
    router.push(exitHref);
  };

  const form = useForm<TeacherCreateFormValues>({
    resolver: zodResolver(teacherCreateSchema),
    defaultValues: {
      employee_number: "",
      full_name: "",
    },
    mode: "onChange",
  });

  const handleSubmit = async (values: TeacherCreateFormValues) => {
    try {
      await createTeacher.mutateAsync({
        employee_number: values.employee_number,
        full_name: values.full_name,
      });
      toast({ title: "Teacher created", description: values.full_name });
      handleExit();
    } catch {
      // The mutation exposes the request error below.
    }
  };

  return (
    <FormProvider {...form}>
      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-4">
        <div className="space-y-2">
          <Label htmlFor="employee_number">Employee number</Label>
          <Input
            id="employee_number"
            placeholder="e.g. TCH-001"
            {...form.register("employee_number")}
            disabled={createTeacher.isPending}
          />
          {form.formState.errors.employee_number && (
            <p className="text-sm text-destructive">
              {form.formState.errors.employee_number.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Label htmlFor="full_name">Full name</Label>
          <Input
            id="full_name"
            placeholder="e.g. Jane Doe"
            {...form.register("full_name")}
            disabled={createTeacher.isPending}
          />
          {form.formState.errors.full_name && (
            <p className="text-sm text-destructive">
              {form.formState.errors.full_name.message}
            </p>
          )}
        </div>

        {createTeacher.error && (
          <p className="text-sm text-destructive">
            {createTeacher.error.message}
          </p>
        )}

        <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
          <Button
            type="button"
            variant="outline"
            onClick={handleExit}
            disabled={createTeacher.isPending}
          >
            Cancel
          </Button>
          <Button
            type="submit"
            disabled={createTeacher.isPending}
          >
            {createTeacher.isPending ? "Creating…" : "Create teacher"}
          </Button>
        </div>
      </form>
    </FormProvider>
  );
}
