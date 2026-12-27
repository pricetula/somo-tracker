"use client";

import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/shared/data-table";
import type { DataTableBulkActionContext, DataTablePage } from "@/components/shared/data-table/types";
import { subjectColumns, getSubjectId } from "../columns";
import { subjectFilters } from "../filters";
import { listSchoolSubjects } from "../api/subjects.api";
import { subjectKeys } from "../api/subjects.keys";
import type { SchoolSubjectWithLevel } from "../types/subjects";

export function SubjectsTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    search?: string;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, unknown>;
  }): Promise<DataTablePage<SchoolSubjectWithLevel>> => {
    const subjects = await listSchoolSubjects();
    // The backend doesn't support pagination/cursor yet, so we return all at once
    return {
      data: subjects,
      nextCursor: null,
      hasMore: false,
    };
  };

  const renderRowActions = (_context: {
    row: SchoolSubjectWithLevel;
    rowId: string;
    refresh: () => void;
  }) => {
    return (
      <>
        <button className="text-sm text-muted-foreground hover:text-foreground" onClick={() => {}}>
          View
        </button>
        <button className="text-sm text-muted-foreground hover:text-foreground" onClick={() => {}}>
          Edit
        </button>
        <button className="text-sm text-muted-foreground hover:text-foreground" onClick={() => {}}>
          Toggle Active
        </button>
      </>
    );
  };

  const renderBulkActions = (context: DataTableBulkActionContext) => {
    return (
      <div className="flex flex-col gap-2 sm:flex-row sm:justify-end">
        <Button variant="outline" size="sm" onClick={context.clearSelection}>
          Clear selection
        </Button>
        <Button variant="outline" size="sm" onClick={context.refresh}>
          Refresh
        </Button>
      </div>
    );
  };

  return (
    <div className="w-full">
      <DataTable<SchoolSubjectWithLevel>
        id="subject-table"
        queryKey={subjectKeys.school.list()}
        columns={subjectColumns}
        fetchPage={fetchPage}
        getRowId={getSubjectId}
        initialFilters={{}}
        initialSorting={[{ id: "code", desc: false }]}
        filters={subjectFilters}
        pageSize={20}
        enableVirtualization
        renderBulkActions={renderBulkActions}
        renderRowActions={renderRowActions}
      />
    </div>
  );
}