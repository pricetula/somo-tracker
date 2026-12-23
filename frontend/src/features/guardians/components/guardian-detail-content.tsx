"use client";

import { Badge } from "@/components/ui/badge";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Separator } from "@/components/ui/separator";
import type { Guardian } from "../api/guardians.api";

export function GuardianDetailContent({ guardian }: { guardian: Guardian }) {
  return (
    <div className="space-y-6">
      <div className="flex items-center gap-4">
        <Avatar className="size-12">
          <AvatarFallback>{guardian.full_name.charAt(0).toUpperCase()}</AvatarFallback>
        </Avatar>
        <div>
          <h1 className="text-lg font-semibold">{guardian.full_name}</h1>
          <p className="text-muted-foreground text-sm">{guardian.email ?? "No email"}</p>
        </div>
      </div>
      <Separator />
      <div className="grid grid-cols-2 gap-4">
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Phone</span>
          <span className="text-sm">{guardian.phone}</span>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Relationship</span>
          <Badge variant="outline">{guardian.relationship}</Badge>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Emergency Contact</span>
          <Badge
            variant={guardian.is_emergency_contact ? "default" : "secondary"}
          >
            {guardian.is_emergency_contact ? "Yes" : "No"}
          </Badge>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Address</span>
          <span className="text-sm">{guardian.address ?? "—"}</span>
        </div>
      </div>
      <div className="grid grid-cols-2 gap-4">
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Created at</span>
          <span className="text-sm">
            {new Date(guardian.created_at).toLocaleDateString()}
          </span>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Updated at</span>
          <span className="text-sm">
            {new Date(guardian.updated_at).toLocaleDateString()}
          </span>
        </div>
      </div>
    </div>
  );
}
