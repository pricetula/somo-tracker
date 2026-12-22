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
import GuardiansAddView from "./guardians-add-view";

export function GuardiansAddDialog() {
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
          <DialogTitle>Create guardian</DialogTitle>
          <DialogDescription>
            Add a new guardian to your school.
          </DialogDescription>
        </DialogHeader>
        <GuardiansAddView exitHref="/guardians" onExit={() => setOpen(false)} />
      </DialogContent>
    </Dialog>
  );
}
