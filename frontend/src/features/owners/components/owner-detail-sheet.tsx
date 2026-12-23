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
import { OwnerDetailContent } from "./owner-detail-content";
import type { Owner } from "../api/owner.api";

interface OwnerDetailSheetProps {
  owner: Owner;
  open?: boolean;
  onClose?: () => void;
}

export function OwnerDetailSheet({
  owner,
  open = true,
  onClose,
}: OwnerDetailSheetProps) {
  return (
    <Sheet open={open} onOpenChange={(next) => {
      if (!next) onClose?.();
    }}>
      <SheetContent side="right" className="sm:max-w-[400px]">
        <SheetHeader>
          <SheetTitle>{owner.name}</SheetTitle>
          <SheetDescription>{owner.email}</SheetDescription>
        </SheetHeader>
        <Separator className="my-4" />
        <OwnerDetailContent owner={owner} />
        <SheetFooter>
          <Button variant="outline" onClick={() => onClose?.()}>
            Close
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
