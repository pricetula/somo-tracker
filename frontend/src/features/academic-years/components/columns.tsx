import type { ColumnDef } from "@tanstack/react-table";
import type { AcademicYear } from "../api/academic-years.api";

export const academicYearColumns: ColumnDef<any, AcademicYear, unknown>[] = [
  {
    id: "year_label",
    accessorKey: "year_label",
    header: "Year Label",
    meta: { width: "200px" },
  },
  {
    id: "start_date",
    accessorKey: "start_date",
    header: "Start Date",
    meta: { width: "150px" },
    cell: ({ row }: { row: { original: AcademicYear } }) => {
      return new Date(row.original.start_date).toLocaleDateString();
    },
  },
  {
    id: "end_date",
    accessorKey: "end_date",
    header: "End Date",
    meta: { width: "150px" },
    cell: ({ row }: { row: { original: AcademicYear } }) => {
      return new Date(row.original.end_date).toLocaleDateString();
    },
  },
  {
    id: "is_active",
    accessorKey: "is_active",
    header: "Active",
    meta: { width: "100px" },
    cell: ({ row }: { row: { original: AcademicYear } }) => {
      return row.original.is_active ? "Yes" : "No";
    },
  },
  {
    id: "is_locked",
    accessorKey: "is_locked",
    header: "Locked",
    meta: { width: "100px" },
    cell: ({ row }: { row: { original: AcademicYear } }) => {
      return row.original.is_locked ? "Yes" : "No";
    },
  },
];

export function getAcademicYearId(row: AcademicYear) {
  return row.id;
}
