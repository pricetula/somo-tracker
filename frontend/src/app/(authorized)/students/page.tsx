"use client";

import { Suspense } from "react";
import { StudentsTable } from "@/features/students/components/students-table";

export default function StudentsListPage() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Students</h1>
          <p className="text-muted-foreground">
            Manage learners enrolled at your school.
          </p>
        </div>
      </div>

      <Suspense fallback={<div className="h-[400px] flex items-center justify-center text-muted-foreground">Loading students…</div>}>
        <StudentsTable />
      </Suspense>
    </div>
  );
}
