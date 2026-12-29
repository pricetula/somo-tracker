"use client";

import { DropdownMenuItem } from "@/components/ui/dropdown-menu";
import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/shared/data-table";
import type { FilterGroup } from "@/components/shared/data-table/types";

import { academicYearColumns, getAcademicYearId } from "./columns";
import { listAcademicYears } from "../api/academic-years.api";
import { academicYearKeys } from "../api/academic-years.keys";
import type { AcademicYear } from "../api/academic-years.api";

export function AcademicYearsTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, string | string[]>;
    search: string;
  }) => listAcademicYears({ ...params });

  const renderRowActions = (_context: {
    row: AcademicYear;
    rowId: string;
    refresh: () => void;
  }) => {
    return (
      <>
        <DropdownMenuItem onSelect={() => {}}>View</DropdownMenuItem>
        <DropdownMenuItem onSelect={() => {}}>Edit</DropdownMenuItem>
        {(!_context.row.is_locked ? (
          <DropdownMenuItem onSelect={() => {}}>Lock</DropdownMenuItem>
        ) : (
          <DropdownMenuItem onSelect={() => {}}>Unlock</DropdownMenuItem>
        ))}
      </>
    );
  };

  return (
    <div className="w-full">
      <DataTable<AcademicYear>
        id="academic-years-table"
        queryKey={academicYearKeys.list()}
        columns={academicYearColumns}
        fetchPage={fetchPage}
        getRowId={getAcademicYearId}
        addUrl="/academic-years/add"
        initialSorting={[{ id: "start_date", desc: true }]}
        initialFilters={{}}
        initialSearch=""
        filterGroups={[]}
        pageSize={20}
        enableRowSelection
        renderRowActions={renderRowActions}
      />
    </div>
  );
}
