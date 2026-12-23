"use client";

import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetFooter,
  SheetTitle,
  SheetDescription,
} from "@/components/ui/sheet";
import { Badge } from "@/components/ui/badge";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Separator } from "@/components/ui/separator";
import { Button } from "@/components/ui/button";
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
          <div className="flex items-center gap-4">
            <Avatar className="size-10">
              <AvatarFallback>{owner.name.charAt(0).toUpperCase()}</AvatarFallback>
            </Avatar>
            <div>
              <SheetTitle>{owner.name}</SheetTitle>
              <SheetDescription>{owner.email}</SheetDescription>
            </div>
          </div>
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
