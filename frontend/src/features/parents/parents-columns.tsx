"use client";

import Link from "next/link";
import type { ColumnDef } from "@tanstack/react-table";
import type { Parent } from "./api/parents.api";

export const parentsColumns: ColumnDef<any, Parent, unknown>[] = [
  {
    id: "full_name",
    accessorKey: "full_name",
    header: "Name",
    meta: { width: "250px" },
    cell: ({ row }: { row: { original: Parent } }) => (
      <Link href={`/parents/${row.original.id}`} className="font-medium hover:underline">
        {row.original.full_name}
      </Link>
    ),
  },
  {
    id: "email",
    accessorKey: "email",
    header: "Email",
    meta: { width: "250px" },
  },
  {
    id: "phone",
    accessorKey: "phone",
    header: "Phone",
    meta: { width: "180px" },
  },
  {
    id: "relationship",
    accessorKey: "relationship",
    header: "Relationship",
    meta: { width: "160px" },
  },
  {
    id: "status",
    accessorKey: "status",
    header: "Status",
    meta: { width: "140px" },
  },
  {
    id: "created_at",
    accessorKey: "created_at",
    header: "Created at",
    meta: { width: "170px" },
    cell: ({ row }: { row: { original: Parent } }) =>
      row.original.created_at
        ? new Date(row.original.created_at).toLocaleDateString()
        : "-",
  },
  {
    id: "updated_at",
    accessorKey: "updated_at",
    header: "Updated at",
    meta: { width: "170px" },
    cell: ({ row }: { row: { original: Parent } }) =>
      row.original.updated_at
        ? new Date(row.original.updated_at).toLocaleDateString()
        : "-",
  },
];

export function getParentId(row: Parent) {
  return row.id;
}
