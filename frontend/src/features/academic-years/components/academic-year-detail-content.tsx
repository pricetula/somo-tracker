"use client";

import { Badge } from "@/components/ui/badge";
import { Separator } from "@/components/ui/separator";
import type { AcademicYear } from "../api/academic-years.api";

export function AcademicYearDetailContent({ year }: { year: AcademicYear }) {
  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-2">
        <span className="text-xs text-muted-foreground uppercase tracking-wider">
          Academic Year
        </span>
        <h1 className="text-2xl font-semibold">{year.year_label}</h1>
      </div>
      <Separator />
      <div className="grid grid-cols-2 gap-6">
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Year Label</span>
          <span className="text-sm font-medium">{year.year_label}</span>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Status</span>
          <Badge variant={year.is_active ? "default" : "secondary"}>
            {year.is_active ? "Active" : "Inactive"}
          </Badge>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Locked</span>
          <Badge variant={year.is_locked ? "destructive" : "outline"}>
            {year.is_locked ? "Locked" : "Unlocked"}
          </Badge>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Start Date</span>
          <span className="text-sm">{new Date(year.start_date).toLocaleDateString()}</span>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">End Date</span>
          <span className="text-sm">{new Date(year.end_date).toLocaleDateString()}</span>
        </div>
      </div>
      <Separator />
      <div className="grid grid-cols-2 gap-4">
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Created at</span>
          <span className="text-sm text-muted-foreground">
            {new Date(year.created_at).toLocaleDateString()}
          </span>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Updated at</span>
          <span className="text-sm text-muted-foreground">
            {new Date(year.updated_at).toLocaleDateString()}
          </span>
        </div>
      </div>
    </div>
  );
}
