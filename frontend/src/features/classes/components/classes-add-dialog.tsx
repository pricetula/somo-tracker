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
import ClassesAddView from "./classes-add-view";

export function ClassesAddDialog() {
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
          <DialogTitle>Create class</DialogTitle>
          <DialogDescription>
            Add a new class to your school.
          </DialogDescription>
        </DialogHeader>
        <ClassesAddView exitHref="/classes" onExit={() => setOpen(false)} />
      </DialogContent>
    </Dialog>
  );
}
