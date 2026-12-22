"use client";

import { useRouter } from "next/navigation";
import { FormProvider, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useCreateClass } from "@/features/classes";
import { classCreateSchema } from "@/features/classes/schemas/class.schema";
import type { ClassCreateFormValues } from "@/features/classes/schemas/class.schema";
import { useToast } from "@/components/ui/use-toast";

type ClassesAddViewProps = {
  exitHref: string;
  onExit?: () => void;
};

export default function ClassesAddView({
  exitHref,
  onExit,
}: Readonly<ClassesAddViewProps>) {
  const router = useRouter();
  const createClass = useCreateClass();
  const { toast } = useToast();

  const handleExit = () => {
    if (onExit) {
      onExit();
      return;
    }
    router.push(exitHref);
  };

  const form = useForm<ClassCreateFormValues>({
    resolver: zodResolver(classCreateSchema),
    defaultValues: {
      grade_year_id: "",
      stream_id: "",
      class_name: "",
    },
    mode: "onChange",
  });

  const handleSubmit = async (values: ClassCreateFormValues) => {
    try {
      await createClass.mutateAsync({
        grade_year_id: values.grade_year_id,
        stream_id: values.stream_id,
        class_name: values.class_name,
      });
      toast({ title: "Class created", description: values.class_name });
      handleExit();
    } catch {
      // The mutation exposes the request error below.
    }
  };

  return (
    <FormProvider {...form}>
      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-4">
        <div className="space-y-2">
          <Label htmlFor="grade_year_id">Grade year</Label>
          <Input
            id="grade_year_id"
            placeholder="Grade year ID"
            {...form.register("grade_year_id")}
            disabled={createClass.isPending}
          />
          {form.formState.errors.grade_year_id && (
            <p className="text-sm text-destructive">
              {form.formState.errors.grade_year_id.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Label htmlFor="stream_id">Stream</Label>
          <Input
            id="stream_id"
            placeholder="Stream ID"
            {...form.register("stream_id")}
            disabled={createClass.isPending}
          />
          {form.formState.errors.stream_id && (
            <p className="text-sm text-destructive">
              {form.formState.errors.stream_id.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Label htmlFor="class_name">Class name</Label>
          <Input
            id="class_name"
            placeholder="e.g. Grade 4A"
            {...form.register("class_name")}
            disabled={createClass.isPending}
          />
          {form.formState.errors.class_name && (
            <p className="text-sm text-destructive">
              {form.formState.errors.class_name.message}
            </p>
          )}
        </div>

        {createClass.error && (
          <p className="text-sm text-destructive">
            {createClass.error.message}
          </p>
        )}

        <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
          <Button
            type="button"
            variant="outline"
            onClick={handleExit}
            disabled={createClass.isPending}
          >
            Cancel
          </Button>
          <Button
            type="submit"
            disabled={createClass.isPending}
          >
            {createClass.isPending ? "Creating…" : "Create class"}
          </Button>
        </div>
      </form>
    </FormProvider>
  );
}
