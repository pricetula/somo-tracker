"use client";

import { Badge } from "@/components/ui/badge";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Separator } from "@/components/ui/separator";
import type { Admin } from "../api/admin.api";

export function AdminDetailContent({ admin }: { admin: Admin }) {
  return (
    <div className="space-y-6">
      <div className="flex items-center gap-4">
        <Avatar className="size-12">
          <AvatarFallback>{admin.name.charAt(0).toUpperCase()}</AvatarFallback>
        </Avatar>
        <div>
          <h1 className="text-lg font-semibold">{admin.name}</h1>
          <p className="text-muted-foreground text-sm">{admin.email}</p>
        </div>
      </div>
      <Separator />
      <div className="grid grid-cols-2 gap-4">
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Role</span>
          <Badge variant="outline">{admin.role}</Badge>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Status</span>
          <Badge
            variant={
              admin.status.toLowerCase() === "active" ? "default" : "secondary"
            }
          >
            {admin.status}
          </Badge>
        </div>
      </div>
      <div className="grid grid-cols-2 gap-4">
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Created at</span>
          <span className="text-sm">
            {new Date(admin.created_at).toLocaleDateString()}
          </span>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Updated at</span>
          <span className="text-sm">
            {new Date(admin.updated_at).toLocaleDateString()}
          </span>
        </div>
      </div>
    </div>
  );
}
