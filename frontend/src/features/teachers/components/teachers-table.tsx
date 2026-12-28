"use client";

import { DataTable } from "@/components/shared/data-table";
import { listTeachers } from "../api/teachers.api";
import { teacherKeys } from "../api/teachers.keys";
import type { Teacher } from "../api/teachers.api";
import { teachersColumns, getTeacherId } from "../teachers-columns";

export function TeachersTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, string | string[]>;
    search: string;
  }) => listTeachers(params);

  const renderRowActions = (_context: {
    row: Teacher;
    rowId: string;
    refresh: () => void;
  }) => {
    return null;
  };

  return (
    <div className="w-full">
      <DataTable<Teacher>
        id="teachers-table"
        queryKey={teacherKeys.list()}
        columns={teachersColumns}
        fetchPage={fetchPage}
        getRowId={getTeacherId}
        addUrl="/invites/add?role=teacher"
        pageSize={20}
        initialSorting={[{ id: "full_name", desc: false }]}
        initialFilters={{}}
        initialSearch=""
        enableVirtualization
        renderRowActions={renderRowActions}
      />
    </div>
  );
}
