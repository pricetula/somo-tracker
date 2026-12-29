"use client";

import { DropdownMenuItem } from "@/components/ui/dropdown-menu";
import { DataTable } from "@/components/shared/data-table";
import type { FilterGroup } from "@/components/shared/data-table/types";

import { academicTermColumns, getAcademicTermId } from "./columns";
import { listAcademicTerms } from "../api/academic-terms.api";
import { academicTermKeys } from "../api/academic-terms.keys";
import type { AcademicTerm } from "../api/academic-terms.api";

interface AcademicTermsTableProps {
  yearId: string;
}

export function AcademicTermsTable({ yearId }: AcademicTermsTableProps) {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, string | string[]>;
    search: string;
  }) => listAcademicTerms({ yearId, ...params });

  const renderRowActions = (_context: {
    row: AcademicTerm;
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
      <DataTable<AcademicTerm>
        id="academic-terms-table"
        queryKey={academicTermKeys.list(yearId)}
        columns={academicTermColumns}
        fetchPage={fetchPage}
        getRowId={getAcademicTermId}
        addUrl="/academic-terms/add"
        initialSorting={[{ id: "sort_order", desc: false }]}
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
