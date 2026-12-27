"use client";

import { Suspense } from "react";
import { AdminsTable } from "@/features/admins/components/admins-table";

export default function AdminsListPage() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Admins</h1>
          <p className="text-muted-foreground">
            Admins can manage the school (users, subjects, grading, terms).
          </p>
        </div>
      </div>

      <Suspense fallback={<div className="h-[400px] flex items-center justify-center text-muted-foreground">Loading admins…</div>}>
        <AdminsTable />
      </Suspense>
    </div>
  );
}
