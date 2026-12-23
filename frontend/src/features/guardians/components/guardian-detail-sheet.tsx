"use client";

import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetFooter,
  SheetTitle,
  SheetDescription,
} from "@/components/ui/sheet";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { GuardianDetailContent } from "./guardian-detail-content";
import type { Guardian } from "../api/guardians.api";

interface GuardianDetailSheetProps {
  guardian: Guardian;
  open?: boolean;
  onClose?: () => void;
}

export function GuardianDetailSheet({
  guardian,
  open = true,
  onClose,
}: GuardianDetailSheetProps) {
  return (
    <Sheet open={open} onOpenChange={(next) => {
      if (!next) onClose?.();
    }}>
      <SheetContent side="right" className="sm:max-w-[400px]">
        <SheetHeader>
          <SheetTitle>{guardian.full_name}</SheetTitle>
          <SheetDescription>{guardian.email ?? "No email"}</SheetDescription>
        </SheetHeader>
        <Separator className="my-4" />
        <GuardianDetailContent guardian={guardian} />
        <SheetFooter>
          <Button variant="outline" onClick={() => onClose?.()}>
            Close
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
