"use client";

import { DropdownMenuItem } from "@/components/ui/dropdown-menu";
import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/shared/data-table";

import { studentsColumns, getStudentId } from "../columns";
import { listStudents, deleteStudents } from "../api/students.api";
import { studentKeys } from "../api/students.keys";
import type { Student } from "../api/students.api";

export function StudentsTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    sorting: { id: string; desc: boolean }[];
  }) => listStudents({ ...params, filters: {} });

  const onDelete = async (ids: string[]) => deleteStudents(ids);

  const renderRowActions = (_context: {
    row: Student;
    rowId: string;
    refresh: () => void;
  }) => {
    return (
      <>
        <DropdownMenuItem onSelect={() => {}}>View</DropdownMenuItem>
        <DropdownMenuItem onSelect={() => {}}>Edit</DropdownMenuItem>
        <DropdownMenuItem onSelect={() => {}}>Deactivate</DropdownMenuItem>
      </>
    );
  };

  return (
    <div className="w-full">
      <DataTable<Student>
        id="student-table"
        queryKey={studentKeys.list()}
        columns={studentsColumns}
        fetchPage={fetchPage}
        getRowId={getStudentId}
        addUrl="/students/add"
        initialSorting={[{ id: "created_at", desc: true }]}
        pageSize={20}
        enableRowSelection
        enableVirtualization
        renderRowActions={renderRowActions}
        onDelete={onDelete}
      />
    </div>
  );
}
