"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import SchoolsAddView from "./schools-add-view";

export function SchoolsAddDialog() {
  const router = useRouter();
  const [open, setOpen] = useState(true);

  return (
    <Dialog
      open={open}
      onOpenChange={setOpen}
      onOpenChangeComplete={(isOpen) => {
        if (!isOpen) {
          router.back();
        }
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Create school</DialogTitle>
          <DialogDescription>
            Add a new school to your organization.
          </DialogDescription>
        </DialogHeader>
        <SchoolsAddView exitHref="/schools" onExit={() => setOpen(false)} />
      </DialogContent>
    </Dialog>
  );
}
