"use client";

import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/shared/data-table";
import type { DataTablePage } from "@/components/shared/data-table/types";
import type { FilterGroup } from "@/components/shared/data-table/types";
import { subjectColumns, getSubjectId } from "../columns";
import { listSchoolSubjects } from "../api/subjects.api";
import { subjectKeys } from "../api/subjects.keys";
import type { SchoolSubjectWithLevel } from "../types/subjects";

const subjectFilterGroups: FilterGroup[] = [
  {
    key: "is_active",
    label: "Status",
    multi: false,
    options: [
      { key: "true", label: "Active" },
      { key: "false", label: "Inactive" },
    ],
  },
  {
    key: "is_compulsory",
    label: "Compulsory",
    multi: false,
    options: [
      { key: "true", label: "Yes" },
      { key: "false", label: "No" },
    ],
  },
];

export function SubjectsTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, string | string[]>;
    search: string;
  }): Promise<DataTablePage<SchoolSubjectWithLevel>> => {
    return listSchoolSubjects(params);
  };

  const renderRowActions = (_context: {
    row: SchoolSubjectWithLevel;
    rowId: string;
    refresh: () => void;
  }) => {
    return (
      <>
        <Button variant="ghost" size="sm" onClick={() => {}}>
          View
        </Button>
        <Button variant="ghost" size="sm" onClick={() => {}}>
          Edit
        </Button>
        <Button variant="ghost" size="sm" onClick={() => {}}>
          Toggle Active
        </Button>
      </>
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
        initialSorting={[{ id: "code", desc: false }]}
        initialFilters={{}}
        initialSearch=""
        filterGroups={subjectFilterGroups}
        pageSize={20}
        enableVirtualization
        renderRowActions={renderRowActions}
      />
    </div>
  );
}
