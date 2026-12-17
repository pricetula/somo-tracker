"use client";

import { useRouter } from "next/navigation";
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

function getSchoolId(row: School) {
  return row.id;
}

export default function SchoolsListPage() {
  const router = useRouter();

  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Schools</h1>
          <p className="text-muted-foreground">
            Manage school configuration for your organization.
          </p>
        </div>
        <Link href="/schools/add">
          <Button variant="outline">Create school</Button>
        </Link>
      </div>

      <DataTable<School>
        id="schools-table"
        queryKey={schoolKeys.list()}
        columns={schoolColumns}
        fetchPage={listSchoolsPage}
        getRowId={getSchoolId}
        pageSize={20}
        enableVirtualization={false}
        onRowClick={(row) => router.push(`/schools/${String(row.id)}`)}
      />
    </div>
  );
}
