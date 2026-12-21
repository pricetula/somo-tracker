"use client";

import type { ColumnDef } from "@tanstack/react-table";
import type { User } from "./types";

export const usersColumns: ColumnDef<any, User, unknown>[] = [
  {
    id: "name",
    accessorKey: "name",
    header: "Name",
    meta: { width: "180px" },
  },
  {
    id: "email",
    accessorKey: "email",
    header: "Email",
    meta: { width: "240px" },
  },
  {
    id: "role",
    accessorKey: "role",
    header: "Role",
    meta: { width: "120px" },
    cell: ({ row }: { row: { original: User } }) => row.original.role ?? "—",
  },
  {
    id: "status",
    accessorKey: "status",
    header: "Status",
    meta: { width: "120px" },
    cell: ({ row }: { row: { original: User } }) => row.original.status,
  },
  {
    id: "created_at",
    accessorKey: "created_at",
    header: "Created at",
    meta: { width: "160px" },
    cell: ({ row }: { row: { original: User } }) => {
      return new Date(row.original.created_at).toLocaleDateString();
    },
  },
];

export function getUserId(row: User) {
  return row.id;
}
