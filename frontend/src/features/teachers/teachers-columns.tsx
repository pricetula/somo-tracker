"use client";

import Link from "next/link";
import type { ColumnDef } from "@tanstack/react-table";
import type { Teacher } from "./api/teachers.api";

export const teachersColumns: ColumnDef<any, Teacher, unknown>[] = [
  {
    id: "full_name",
    accessorKey: "full_name",
    header: "Name",
    meta: { width: "250px" },
    cell: ({ row }: { row: { original: Teacher } }) => (
      <Link href={`/teachers/${row.original.id}`} className="font-medium hover:underline">
        {row.original.full_name}
      </Link>
    ),
  },
  {
    id: "employee_number",
    accessorKey: "employee_number",
    header: "Employee Number",
    meta: { width: "200px" },
  },
  {
    id: "created_at",
    accessorKey: "created_at",
    header: "Created at",
    meta: { width: "170px" },
    cell: ({ row }: { row: { original: Teacher } }) =>
      row.original.created_at
        ? new Date(row.original.created_at).toLocaleDateString()
        : "-",
  },
  {
    id: "updated_at",
    accessorKey: "updated_at",
    header: "Updated at",
    meta: { width: "170px" },
    cell: ({ row }: { row: { original: Teacher } }) =>
      row.original.updated_at
        ? new Date(row.original.updated_at).toLocaleDateString()
        : "-",
  },
];

export function getTeacherId(row: Teacher) {
  return row.id;
}
