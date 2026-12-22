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
import TeachersAddView from "./teachers-add-view";

export function TeachersAddDialog() {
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
          <DialogTitle>Create teacher</DialogTitle>
          <DialogDescription>
            Add a new teacher to your school.
          </DialogDescription>
        </DialogHeader>
        <TeachersAddView exitHref="/teachers" onExit={() => setOpen(false)} />
      </DialogContent>
    </Dialog>
  );
}
