"use client";

import { Suspense } from "react";
import { ParentsTable } from "@/features/parents/components/parents-table";

export default function ParentsListPage() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Parents</h1>
          <p className="text-muted-foreground">
            Manage parents at your school.
          </p>
        </div>
      </div>

      <Suspense
        fallback={
          <div className="h-100 flex items-center justify-center text-muted-foreground">
            Loading parents…
          </div>
        }
      >
        <ParentsTable />
      </Suspense>
    </div>
  );
}
