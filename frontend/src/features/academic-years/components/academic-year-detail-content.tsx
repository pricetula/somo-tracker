"use client";

import { Badge } from "@/components/ui/badge";
import { Separator } from "@/components/ui/separator";
import type { AcademicYear } from "../api/academic-years.api";
import type { AcademicTerm } from "@/features/academic-terms/api/academic-terms.api";

export function AcademicYearDetailContent({
  year,
  terms = [],
}: {
  year: AcademicYear;
  terms?: AcademicTerm[];
}) {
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
          <span className="text-sm">
            {new Date(year.start_date).toLocaleDateString()}
          </span>
        </div>
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">End Date</span>
          <span className="text-sm">
            {new Date(year.end_date).toLocaleDateString()}
          </span>
        </div>
      </div>
      <Separator />

      {/* Terms section */}
      <div>
        <div className="flex items-center justify-between mb-3">
          <span className="text-xs text-muted-foreground uppercase tracking-wider">
            Terms
          </span>
        </div>
        {terms.length === 0 ? (
          <p className="text-xs text-muted-foreground">
            No terms defined for this academic year yet.
          </p>
        ) : (
          <div className="space-y-2">
            {[...terms]
              .sort((a, b) => (a.sort_order ?? 0) - (b.sort_order ?? 0))
              .map((term) => {
                const start = new Date(term.start_date);
                const end = new Date(term.end_date);
                return (
                  <div
                    key={term.id}
                    className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 p-3 rounded-md border border-input bg-muted/50"
                  >
                    <div className="flex items-center gap-3">
                      <span className="text-xs font-bold rounded px-2 py-0.5 bg-primary text-primary-foreground">
                        #{term.sort_order}
                      </span>
                      <div>
                        <span className="text-sm font-medium">
                          {term.term_name}
                        </span>
                        <p className="text-xs text-muted-foreground">
                          {start.toLocaleDateString()} –
                          {end.toLocaleDateString()}
                        </p>
                      </div>
                    </div>
                    <div className="flex gap-2 sm:flex-row">
                      <Badge
                        variant={term.is_active ? "default" : "secondary"}
                      >
                        {term.is_active ? "Active" : "Inactive"}
                      </Badge>
                      <Badge
                        variant={term.is_locked ? "destructive" : "outline"}
                      >
                        {term.is_locked ? "Locked" : "Unlocked"}
                      </Badge>
                    </div>
                  </div>
                );
              })}
          </div>
        )}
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
