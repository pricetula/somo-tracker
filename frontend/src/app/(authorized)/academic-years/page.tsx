"use client";

import { Suspense } from "react";
import { AcademicYearsTable } from "@/features/academic-years/components/academic-years-table";

export default function AcademicYearsListPage() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Academic Years</h1>
          <p className="text-muted-foreground text-sm">
            Manage academic years for your school.
          </p>
        </div>
      </div>

      <Suspense
        fallback={
          <div className="h-100 flex items-center justify-center text-muted-foreground">
            Loading academic years…
          </div>
        }
      >
        <AcademicYearsTable />
      </Suspense>
    </div>
  );
}
