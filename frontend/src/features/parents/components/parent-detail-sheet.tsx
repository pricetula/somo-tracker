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
import { ParentDetailContent } from "./parent-detail-content";
import type { Parent } from "../api/parents.api";

interface ParentDetailSheetProps {
  parent: Parent;
  open?: boolean;
  onClose?: () => void;
}

export function ParentDetailSheet({
  parent,
  open = true,
  onClose,
}: ParentDetailSheetProps) {
  return (
    <Sheet open={open} onOpenChange={(next) => {
      if (!next) onClose?.();
    }}>
      <SheetContent side="right" className="sm:max-w-[400px]">
        <SheetHeader>
          <SheetTitle>{parent.full_name}</SheetTitle>
          <SheetDescription>{parent.email}</SheetDescription>
        </SheetHeader>
        <Separator className="my-4" />
        <ParentDetailContent parent={parent} />
        <SheetFooter>
          <Button variant="outline" onClick={() => onClose?.()}>
            Close
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
