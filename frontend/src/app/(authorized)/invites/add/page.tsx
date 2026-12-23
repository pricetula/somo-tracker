"use client";

import { useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";

import { InvitesAddView } from "@/features/invites";
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from "@/components/ui/sheet";

/**
 * Intercepted invitation form.
 *
 * Navigating to /invites/add opens the invite form in a sheet overlay
 * instead of a full page, preserving the list page context behind it.
 * Accepts an optional ?role= query param to pre-select the invite role.
 * Exiting (cancel, submit, or close) returns to /invites.
 */
export default function InvitesAddPage() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const role = (searchParams.get("role") as
    | "guardian"
    | "teacher"
    | "admin"
    | "owner"
    | null) ?? "teacher";
  const [open, setOpen] = useState(true);

  const handleExit = () => {
    setOpen(false);
    router.push("/invites");
  };

  return (
    <Sheet
      open={open}
      onOpenChange={(next) => {
        setOpen(next);
        if (!next) {
          router.push("/invites");
        }
      }}
    >
      <SheetContent>
        <SheetHeader>
          <SheetTitle>Invite member</SheetTitle>
          <SheetDescription>
            Invite a new member to join your school.
          </SheetDescription>
        </SheetHeader>
        <InvitesAddView exitHref="/invites" onExit={handleExit} defaultRole={role} />
      </SheetContent>
    </Sheet>
  );
}
