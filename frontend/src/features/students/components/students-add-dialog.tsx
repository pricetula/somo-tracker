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
import StudentsAddView from "./students-add-view";

export function StudentsAddDialog() {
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
          <DialogTitle>Create student</DialogTitle>
          <DialogDescription>
            Add a new student to your school.
          </DialogDescription>
        </DialogHeader>
        <StudentsAddView exitHref="/students" onExit={() => setOpen(false)} />
      </DialogContent>
    </Dialog>
  );
}
