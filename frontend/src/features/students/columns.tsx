import type { ColumnDef } from "@tanstack/react-table";
import type { Student } from "./api/students.api";

export const studentsColumns: ColumnDef<any, Student, unknown>[] = [
  {
    id: "full_name",
    accessorKey: "full_name",
    header: "Full name",
    meta: { width: "200px" },
  },
  {
    id: "admission_number",
    accessorKey: "admission_number",
    header: "Admission number",
    meta: { width: "150px" },
  },
  {
    id: "created_at",
    accessorKey: "created_at",
    header: "Created at",
    meta: { width: "160px" },
    cell: ({ row }: { row: { original: Student } }) => {
      return new Date(row.original.created_at).toLocaleDateString();
    },
  },
];

export function getStudentId(row: Student) {
  return row.id;
}
