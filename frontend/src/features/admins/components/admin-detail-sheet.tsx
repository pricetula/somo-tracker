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
import { AdminDetailContent } from "./admin-detail-content";
import type { Admin } from "../api/admin.api";

interface AdminDetailSheetProps {
  admin: Admin;
  open?: boolean;
  onClose?: () => void;
}

export function AdminDetailSheet({
  admin,
  open = true,
  onClose,
}: AdminDetailSheetProps) {
  return (
    <Sheet open={open} onOpenChange={(next) => {
      if (!next) onClose?.();
    }}>
      <SheetContent side="right" className="sm:max-w-[400px]">
        <SheetHeader>
          <SheetTitle>{admin.name}</SheetTitle>
          <SheetDescription>{admin.email}</SheetDescription>
        </SheetHeader>
        <Separator className="my-4" />
        <AdminDetailContent admin={admin} />
        <SheetFooter>
          <Button variant="outline" onClick={() => onClose?.()}>
            Close
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
