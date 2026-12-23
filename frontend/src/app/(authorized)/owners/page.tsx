"use client";

import { Suspense } from "react";
import { OwnersTable } from "@/features/owners/components/owners-table";

export default function OwnersListPage() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Owners</h1>
          <p className="text-muted-foreground">
            Owners have full control over the school.
          </p>
        </div>
      </div>

      <Suspense fallback={<div className="h-[400px] flex items-center justify-center text-muted-foreground">Loading owners…</div>}>
        <OwnersTable />
      </Suspense>
    </div>
  );
}
