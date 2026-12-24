"use client";

import { Suspense } from "react";
import { TeachersTable } from "@/features/teachers/components/teachers-table";

export default function TeachersListPage() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Teachers</h1>
          <p className="text-muted-foreground text-sm">
            Manage teachers at your school.
          </p>
        </div>
      </div>

      <Suspense
        fallback={
          <div className="h-100 flex items-center justify-center text-muted-foreground">
            Loading teachers…
          </div>
        }
      >
        <TeachersTable />
      </Suspense>
    </div>
  );
}
