"use client";

import { useSearchParams } from "next/navigation";
import { DataTable } from "@/components/shared/data-table";
import { listAcademicTerms } from "@/features/schools";
import type { AcademicTerm } from "@/features/schools";
import type { ColumnDef } from "@tanstack/react-table";

const academicTermColumns: ColumnDef<any, AcademicTerm, unknown>[] = [
  {
    id: "term_name",
    accessorKey: "termName",
    header: "Term Name",
    meta: { width: "200px" },
  },
  {
    id: "start_date",
    accessorKey: "startDate",
    header: "Start Date",
    meta: { width: "150px" },
    cell: ({ row }: { row: { original: AcademicTerm } }) =>
      row.original.startDate ? new Date(row.original.startDate).toLocaleDateString() : "-",
  },
  {
    id: "end_date",
    accessorKey: "endDate",
    header: "End Date",
    meta: { width: "150px" },
    cell: ({ row }: { row: { original: AcademicTerm } }) =>
      row.original.endDate ? new Date(row.original.endDate).toLocaleDateString() : "-",
  },
  {
    id: "sort_order",
    accessorKey: "sortOrder",
    header: "Sort Order",
    meta: { width: "120px" },
    cell: ({ row }: { row: { original: AcademicTerm } }) =>
      String(row.original.sortOrder),
  },
];

function getAcademicTermId(row: AcademicTerm) {
  return row.id;
}

export default function AcademicYearsPage() {
  const searchParams = useSearchParams();
  const yearId = searchParams.get("yearId") ?? "";

  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    search?: string;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, unknown>;
  }) => listAcademicTerms(yearId);

  if (!yearId) {
    return (
      <div className="flex min-h-screen flex-col items-center justify-center p-4">
        <div className="text-center">
          <h1 className="text-2xl font-semibold">Academic Terms</h1>
          <p className="text-muted-foreground mt-2">
            Please provide a year ID to view terms, e.g.{" "}
            <code>?yearId=...</code>
          </p>
        </div>
      </div>
    );
  }

  return (
    <div className="w-full max-w-4xl mx-auto p-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4 mb-6">
        <div>
          <h1 className="text-2xl font-semibold">Academic Terms</h1>
          <p className="text-muted-foreground">
            Terms for academic year {yearId}.
          </p>
        </div>
      </div>

      <DataTable<AcademicTerm>
        id="academic-terms-table"
        queryKey={["academic-terms", yearId]}
        columns={academicTermColumns}
        fetchPage={fetchPage}
        getRowId={getAcademicTermId}
        pageSize={20}
        enableRowSelection={false}
        enableVirtualization={false}
      />
    </div>
  );
}
