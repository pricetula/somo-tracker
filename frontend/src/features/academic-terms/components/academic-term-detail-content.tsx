"use client";

import { Badge } from "@/components/ui/badge";
import { Separator } from "@/components/ui/separator";
import type { AcademicTerm } from "../api/academic-terms.api";

export function AcademicTermDetailContent({ term }: { term: AcademicTerm }) {
  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-2">
        <span className="text-xs text-muted-foreground uppercase tracking-wider">
          Academic Term
        </span>
        <h1 className="text-2xl font-semibold">{term.term_name}</h1>
      </div>
      <Separator />
      <div className="grid grid-cols-2 gap-6">
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Term Name</span>
          <span className="text-sm font-medium">{term.term_name}</span>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Sort Order</span>
          <span className="text-sm font-medium">{term.sort_order}</span>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Status</span>
          <Badge variant={term.is_active ? "default" : "secondary"}>
            {term.is_active ? "Active" : "Inactive"}
          </Badge>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Locked</span>
          <Badge variant={term.is_locked ? "destructive" : "outline"}>
            {term.is_locked ? "Locked" : "Unlocked"}
          </Badge>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Start Date</span>
          <span className="text-sm">{new Date(term.start_date).toLocaleDateString()}</span>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">End Date</span>
          <span className="text-sm">{new Date(term.end_date).toLocaleDateString()}</span>
        </div>
      </div>
      <Separator />
      <div className="grid grid-cols-2 gap-4">
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Academic Year</span>
          <span className="text-sm text-muted-foreground">{term.academic_year_id}</span>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">Created at</span>
          <span className="text-sm text-muted-foreground">
            {new Date(term.created_at).toLocaleDateString()}
          </span>
        </div>
      </div>
    </div>
  );
}
