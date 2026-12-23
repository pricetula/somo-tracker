"use client";

import Link from "next/link";
import type { ColumnDef } from "@tanstack/react-table";
import type { Owner } from "./api/owner.api";

export const ownersColumns: ColumnDef<any, Owner, unknown>[] = [
  {
    id: "name",
    accessorKey: "name",
    header: "Name",
    meta: { width: "250px" },
    cell: ({ row }: { row: { original: Owner } }) => (
      <Link href={`/owners/${row.original.id}`} className="font-medium hover:underline">
        {row.original.name}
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
    id: "role",
    accessorKey: "role",
    header: "Role",
    meta: { width: "150px" },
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
    cell: ({ row }: { row: { original: Owner } }) =>
      row.original.created_at
        ? new Date(row.original.created_at).toLocaleDateString()
        : "-",
  },
  {
    id: "updated_at",
    accessorKey: "updated_at",
    header: "Updated at",
    meta: { width: "170px" },
    cell: ({ row }: { row: { original: Owner } }) =>
      row.original.updated_at
        ? new Date(row.original.updated_at).toLocaleDateString()
        : "-",
  },
];

export function getOwnerId(row: Owner) {
  return row.id;
}
