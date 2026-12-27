"use client";

import { useRouter } from "next/navigation";
import { FormProvider, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useCreateGuardian } from "@/features/guardians";
import { guardianCreateSchema } from "@/features/guardians/schemas/guardian.schema";
import type { GuardianCreateFormValues } from "@/features/guardians/schemas/guardian.schema";
import { useToast } from "@/components/ui/use-toast";

type GuardiansAddViewProps = {
  exitHref: string;
  onExit?: () => void;
};

export default function GuardiansAddView({
  exitHref,
  onExit,
}: Readonly<GuardiansAddViewProps>) {
  const router = useRouter();
  const createGuardian = useCreateGuardian();
  const { toast } = useToast();

  const handleExit = () => {
    if (onExit) {
      onExit();
      return;
    }
    router.push(exitHref);
  };

  const form = useForm<GuardianCreateFormValues>({
    resolver: zodResolver(guardianCreateSchema),
    defaultValues: {
      full_name: "",
      phone: "",
      email: "",
      relationship: "",
      address: "",
      is_emergency_contact: false,
    },
    mode: "onChange",
  });

  const handleSubmit = async (values: GuardianCreateFormValues) => {
    try {
      await createGuardian.mutateAsync({
        full_name: values.full_name,
        phone: values.phone,
        email: values.email || undefined,
        relationship: values.relationship,
        address: values.address || undefined,
        is_emergency_contact: values.is_emergency_contact,
      });
      toast({ title: "Guardian created", description: values.full_name });
      handleExit();
    } catch {
      // The mutation exposes the request error below.
    }
  };

  return (
    <FormProvider {...form}>
      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-4">
        <div className="space-y-2">
          <Label htmlFor="full_name">Full name</Label>
          <Input
            id="full_name"
            placeholder="e.g. Jane Doe"
            {...form.register("full_name")}
            disabled={createGuardian.isPending}
          />
          {form.formState.errors.full_name && (
            <p className="text-sm text-destructive">
              {form.formState.errors.full_name.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Label htmlFor="phone">Phone number</Label>
          <Input
            id="phone"
            placeholder="e.g. +254 700 123456"
            {...form.register("phone")}
            disabled={createGuardian.isPending}
          />
          {form.formState.errors.phone && (
            <p className="text-sm text-destructive">
              {form.formState.errors.phone.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Label htmlFor="email">Email</Label>
          <Input
            id="email"
            placeholder="e.g. jane.doe@example.com"
            {...form.register("email")}
            disabled={createGuardian.isPending}
          />
          {form.formState.errors.email && (
            <p className="text-sm text-destructive">
              {form.formState.errors.email.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Label htmlFor="relationship">Relationship</Label>
          <Input
            id="relationship"
            placeholder="e.g. mother, father, guardian"
            {...form.register("relationship")}
            disabled={createGuardian.isPending}
          />
          {form.formState.errors.relationship && (
            <p className="text-sm text-destructive">
              {form.formState.errors.relationship.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Label htmlFor="address">Address</Label>
          <Input
            id="address"
            placeholder="e.g. Nairobi, Kenya"
            {...form.register("address")}
            disabled={createGuardian.isPending}
          />
          {form.formState.errors.address && (
            <p className="text-sm text-destructive">
              {form.formState.errors.address.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <label className="flex items-center space-x-2">
            <Input
              id="is_emergency_contact"
              type="checkbox"
              {...form.register("is_emergency_contact")}
              disabled={createGuardian.isPending}
            />
            <span>Emergency contact</span>
          </label>
          {form.formState.errors.is_emergency_contact && (
            <p className="text-sm text-destructive">
              {form.formState.errors.is_emergency_contact.message}
            </p>
          )}
        </div>

        {createGuardian.error && (
          <p className="text-sm text-destructive">
            {createGuardian.error.message}
          </p>
        )}

        <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
          <Button
            type="button"
            variant="outline"
            onClick={handleExit}
            disabled={createGuardian.isPending}
          >
            Cancel
          </Button>
          <Button
            type="submit"
            disabled={createGuardian.isPending}
          >
            {createGuardian.isPending ? "Creating…" : "Create guardian"}
          </Button>
        </div>
      </form>
    </FormProvider>
  );
}
