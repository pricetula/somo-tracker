"use client";

import { useRouter } from "next/navigation";
import { Controller, FormProvider, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Combobox,
  ComboboxContent,
  ComboboxInput,
  ComboboxItem,
} from "@/components/ui/combobox";
import { useCreateInvite } from "@/features/invites";
import { inviteCreateSchema } from "@/features/invites/schemas/invite.schema";
import type { InviteCreateFormValues } from "@/features/invites/schemas/invite.schema";
import { useToast } from "@/components/ui/use-toast";

type InvitesAddViewProps = {
  exitHref: string;
  onExit?: () => void;
  defaultRole?: InviteCreateFormValues["role"];
};

/**
 * Invite form shared by the full-page route and any future dialog variant.
 * The container decides how exiting the form is handled.
 */
export default function InvitesAddView({
  exitHref,
  onExit,
  defaultRole,
}: Readonly<InvitesAddViewProps>) {
  const router = useRouter();
  const createInvite = useCreateInvite();
  const { toast } = useToast();

  const handleExit = () => {
    if (onExit) {
      onExit();
      return;
    }
    router.push(exitHref);
  };

  const form = useForm<InviteCreateFormValues>({
    resolver: zodResolver(inviteCreateSchema),
    defaultValues: {
      email: "",
      role: defaultRole ?? "teacher",
    },
    mode: "onChange",
  });

  const handleSubmit = async (values: InviteCreateFormValues) => {
    try {
      await createInvite.mutateAsync(values);
      toast({ title: "Invite sent", description: values.email });
      handleExit();
    } catch {
      // The mutation exposes the request error below.
    }
  };

  return (
    <FormProvider {...form}>
      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-4">
        <div className="space-y-2">
          <Label htmlFor="invite_email">Email address</Label>
          <Input
            id="invite_email"
            type="email"
            placeholder="teacher@example.com"
            {...form.register("email")}
            disabled={createInvite.isPending}
          />
          {form.formState.errors.email && (
            <p className="text-sm text-destructive">
              {form.formState.errors.email.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Label htmlFor="invite_first_name">First name</Label>
          <Input
            id="invite_first_name"
            placeholder="Jane"
            {...form.register("first_name")}
            disabled={createInvite.isPending}
          />
          {form.formState.errors.first_name && (
            <p className="text-sm text-destructive">
              {form.formState.errors.first_name.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Label htmlFor="invite_last_name">Last name</Label>
          <Input
            id="invite_last_name"
            placeholder="Teacher"
            {...form.register("last_name")}
            disabled={createInvite.isPending}
          />
          {form.formState.errors.last_name && (
            <p className="text-sm text-destructive">
              {form.formState.errors.last_name.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Label htmlFor="invite_role">Role</Label>
          <Controller
            control={form.control}
            name="role"
            defaultValue="teacher"
            render={({ field }) => (
              <Combobox
                value={field.value ?? undefined}
                onValueChange={(value) => field.onChange(value ?? undefined)}
                disabled={createInvite.isPending}
              >
                <ComboboxInput
                  id="invite_role"
                  placeholder="Select a role"
                  showTrigger
                  disabled={createInvite.isPending}
                />
                <ComboboxContent>
                  <ComboboxItem value="guardian">Guardian</ComboboxItem>
                  <ComboboxItem value="teacher">Teacher</ComboboxItem>
                  <ComboboxItem value="admin">Admin</ComboboxItem>
                  <ComboboxItem value="owner">Owner</ComboboxItem>
                </ComboboxContent>
              </Combobox>
            )}
          />
          {form.formState.errors.role && (
            <p className="text-sm text-destructive">
              {form.formState.errors.role.message}
            </p>
          )}
        </div>

        {createInvite.error && (
          <p className="text-sm text-destructive">
            {createInvite.error.message}
          </p>
        )}

        <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
          <Button
            type="button"
            variant="outline"
            onClick={handleExit}
            disabled={createInvite.isPending}
          >
            Cancel
          </Button>
          <Button
            type="submit"
            disabled={createInvite.isPending}
          >
            {createInvite.isPending ? "Sending…" : "Send invite"}
          </Button>
        </div>
      </form>
    </FormProvider>
  );
}
