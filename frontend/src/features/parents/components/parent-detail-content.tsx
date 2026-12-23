"use client";

import { Badge } from "@/components/ui/badge";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Separator } from "@/components/ui/separator";
import type { Parent } from "../api/parents.api";

export function ParentDetailContent({ parent }: { parent: Parent }) {
  return (
    <div className="space-y-6">
      <div className="flex items-center gap-4">
        <Avatar className="size-12">
          <AvatarFallback>{parent.full_name.charAt(0).toUpperCase()}</AvatarFallback>
        </Avatar>
        <div>
          <h1 className="text-lg font-semibold">{parent.full_name}</h1>
          <p className="text-muted-foreground text-sm">{parent.email}</p>
        </div>
      </div>
      <Separator />
      <div className="grid grid-cols-2 gap-4">
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Phone</span>
          <span className="text-sm">{parent.phone}</span>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Relationship</span>
          <Badge variant="outline">{parent.relationship}</Badge>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Status</span>
          <Badge
            variant={
              parent.status.toLowerCase() === "active" ? "default" : "secondary"
            }
          >
            {parent.status}
          </Badge>
        </div>
      </div>
      <div className="grid grid-cols-2 gap-4">
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Created at</span>
          <span className="text-sm">
            {new Date(parent.created_at).toLocaleDateString()}
          </span>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Updated at</span>
          <span className="text-sm">
            {new Date(parent.updated_at).toLocaleDateString()}
          </span>
        </div>
      </div>
    </div>
  );
}
