"use client";

import { Badge } from "@/components/ui/badge";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import type { Owner } from "../api/owner.api";

interface OwnerDetailContentProps {
  owner: Owner;
  onBack?: () => void;
}

export function OwnerDetailContent({ owner, onBack }: OwnerDetailContentProps) {
  return (
    <div className="space-y-6">
      {onBack && (
        <Button variant="outline" size="sm" onClick={onBack}>
          ← Back to owners
        </Button>
      )}
      <div className="flex items-center gap-4">
        <Avatar className="size-12">
          <AvatarFallback>{owner.name.charAt(0).toUpperCase()}</AvatarFallback>
        </Avatar>
        <div>
          <h1 className="text-lg font-semibold">{owner.name}</h1>
          <p className="text-muted-foreground text-sm">{owner.email}</p>
        </div>
      </div>
      <Separator />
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
  );
}
