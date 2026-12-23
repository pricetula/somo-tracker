"use client";

import { useState } from "react";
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
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { XIcon } from "lucide-react";
import type { Owner } from "../api/owner.api";

interface OwnerDetailSheetProps {
  owner: Owner;
}

export function OwnerDetailSheet({ owner }: OwnerDetailSheetProps) {
  const [open, setOpen] = useState(true);

  return (
    <Sheet open={open} onOpenChange={setOpen}>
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
        <div className="p-6 space-y-4">
          <div className="grid grid-cols-2 gap-4">
            <div className="flex flex-col gap-1">
              <span className="text-xs text-muted-foreground">Role</span>
              <Badge variant="outline">{owner.role}</Badge>
            </div>
            <div className="flex flex-col gap-1">
              <span className="text-xs text-muted-foreground">Status</span>
              <Badge
                variant={
                  owner.status.toLowerCase() === "active" ? "default" : "secondary"
                }
              >
                {owner.status}
              </Badge>
            </div>
          </div>
          <div className="grid grid-cols-2 gap-4">
            <div className="flex flex-col gap-1">
              <span className="text-xs text-muted-foreground">Created at</span>
              <span className="text-sm">
                {new Date(owner.created_at).toLocaleDateString()}
              </span>
            </div>
            <div className="flex flex-col gap-1">
              <span className="text-xs text-muted-foreground">Updated at</span>
              <span className="text-sm">
                {new Date(owner.updated_at).toLocaleDateString()}
              </span>
            </div>
          </div>
        </div>
        <SheetFooter>
          <Button variant="outline" onClick={() => setOpen(false)}>
            Close
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
