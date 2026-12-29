import type { ColumnDef } from "@tanstack/react-table";
import type { AcademicTerm } from "../api/academic-terms.api";

export const academicTermColumns: ColumnDef<any, AcademicTerm, unknown>[] = [
  {
    id: "term_name",
    accessorKey: "term_name",
    header: "Term Name",
    meta: { width: "200px" },
  },
  {
    id: "sort_order",
    accessorKey: "sort_order",
    header: "Sort Order",
    meta: { width: "120px" },
  },
  {
    id: "start_date",
    accessorKey: "start_date",
    header: "Start Date",
    meta: { width: "150px" },
    cell: ({ row }: { row: { original: AcademicTerm } }) => {
      return new Date(row.original.start_date).toLocaleDateString();
    },
  },
  {
    id: "end_date",
    accessorKey: "end_date",
    header: "End Date",
    meta: { width: "150px" },
    cell: ({ row }: { row: { original: AcademicTerm } }) => {
      return new Date(row.original.end_date).toLocaleDateString();
    },
  },
  {
    id: "is_active",
    accessorKey: "is_active",
    header: "Active",
    meta: { width: "100px" },
    cell: ({ row }: { row: { original: AcademicTerm } }) => {
      return row.original.is_active ? "Yes" : "No";
    },
  },
  {
    id: "is_locked",
    accessorKey: "is_locked",
    header: "Locked",
    meta: { width: "100px" },
    cell: ({ row }: { row: { original: AcademicTerm } }) => {
      return row.original.is_locked ? "Yes" : "No";
    },
  },
];

export function getAcademicTermId(row: AcademicTerm) {
  return row.id;
}
