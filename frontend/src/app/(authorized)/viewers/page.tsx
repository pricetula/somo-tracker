"use client";

import { Suspense } from "react";
import { ViewersTable } from "@/features/viewers/components/viewers-table";

export default function ViewersListPage() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Viewers</h1>
          <p className="text-muted-foreground">
            Viewers can only read school data.
          </p>
        </div>
      </div>

      <Suspense fallback={<div className="h-[400px] flex items-center justify-center text-muted-foreground">Loading viewers…</div>}>
        <ViewersTable />
      </Suspense>
    </div>
  );
}
