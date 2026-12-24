"use client";

import { Badge } from "@/components/ui/badge";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Separator } from "@/components/ui/separator";
import type { Teacher } from "../api/teachers.api";

export function TeacherDetailContent({ teacher }: { teacher: Teacher }) {
  return (
    <div className="space-y-6">
      <div className="flex items-center gap-4">
        <Avatar className="size-12">
          <AvatarFallback>{teacher.full_name.charAt(0).toUpperCase()}</AvatarFallback>
        </Avatar>
        <div>
          <h1 className="text-lg font-semibold">{teacher.full_name}</h1>
          <p className="text-muted-foreground text-sm">{teacher.employee_number}</p>
        </div>
      </div>
      <Separator />
      <div className="grid grid-cols-2 gap-4">
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Employee Number</span>
          <span className="text-sm">{teacher.employee_number}</span>
        </div>
      </div>
      <div className="grid grid-cols-2 gap-4">
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Created at</span>
          <span className="text-sm">
            {new Date(teacher.created_at).toLocaleDateString()}
          </span>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Updated at</span>
          <span className="text-sm">
            {new Date(teacher.updated_at).toLocaleDateString()}
          </span>
        </div>
      </div>
    </div>
  );
}
