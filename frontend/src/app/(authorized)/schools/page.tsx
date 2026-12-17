"use client";

import { Suspense } from "react";
import Link from "next/link";
import type { ColumnDef } from "@tanstack/react-table";
import type { School } from "@/features/schools";
import { DataTable } from "@/components/shared/data-table";
import { Button } from "@/components/ui/button";
import { listSchoolsPage } from "@/features/schools/api/schools.api";
import { schoolKeys } from "@/features/schools/api/schools.keys";

const schoolColumns: ColumnDef<any, School, unknown>[] = [
  {
    id: "name",
    accessorKey: "name",
    header: "Name",
    meta: { width: "250px" },
  },
  {
    id: "status",
    accessorKey: "status",
    header: "Status",
    meta: { width: "140px" },
  },
  {
    id: "created_at",
    accessorKey: "createdAt",
    header: "Created at",
    meta: { width: "170px" },
    cell: ({ row }: { row: { original: School } }) =>
      row.original.createdAt
        ? new Date(row.original.createdAt).toLocaleDateString()
        : "-",
  },
];

export default function SchoolsListPage() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
        <div>
          <h1 className="font-semibold">Schools</h1>
          <p>Manage schools for your organization.</p>
        </div>
        <Link href="/schools/add">
          <Button variant="outline">Create school</Button>
        </Link>
      </div>

      <Suspense fallback={<div className="h-[400px] flex items-center justify-center text-muted-foreground">Loading schools…</div>}>
        <DataTable<School>
          id="schools-table"
          queryKey={schoolKeys.list()}
          columns={schoolColumns}
          fetchPage={listSchoolsPage}
          getRowId={(row) => row.id}
          pageSize={20}
          enableVirtualization={false}
        />
      </Suspense>
    </div>
  );
}
