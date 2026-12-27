"use client";

import { Suspense } from "react";
import { SubjectsTable } from "@/features/subjects/components/subjects-table";

export default function SubjectsListPage() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Subjects</h1>
          <p className="text-muted-foreground">
            Manage subjects and curriculum for your school.
          </p>
        </div>
      </div>

      <Suspense fallback={<div className="h-[400px] flex items-center justify-center text-muted-foreground">Loading subjects…</div>}>
        <SubjectsTable />
      </Suspense>
    </div>
  );
}