"use client";

import Link from "next/link";
import type { ColumnDef } from "@tanstack/react-table";
import type { Guardian } from "./api/guardians.api";

export const guardiansColumns: ColumnDef<any, Guardian, unknown>[] = [
  {
    id: "full_name",
    accessorKey: "full_name",
    header: "Name",
    meta: { width: "250px" },
    cell: ({ row }: { row: { original: Guardian } }) => (
      <Link href={`/guardians/${row.original.id}`} className="font-medium hover:underline">
        {row.original.full_name}
      </Link>
    ),
  },
  {
    id: "phone",
    accessorKey: "phone",
    header: "Phone",
    meta: { width: "180px" },
  },
  {
    id: "email",
    accessorKey: "email",
    header: "Email",
    meta: { width: "220px" },
  },
  {
    id: "relationship",
    accessorKey: "relationship",
    header: "Relationship",
    meta: { width: "160px" },
  },
  {
    id: "is_emergency_contact",
    accessorKey: "is_emergency_contact",
    header: "Emergency Contact",
    meta: { width: "140px" },
    cell: ({ row }: { row: { original: Guardian } }) => (
      <span className="inline-flex items-center gap-1">
        {row.original.is_emergency_contact ? (
          <span className="text-green-600 dark:text-green-400">✓</span>
        ) : (
          <span className="text-gray-400 dark:text-gray-600">✗</span>
        )}
        <span className="text-sm">{row.original.is_emergency_contact ? "Yes" : "No"}</span>
      </span>
    ),
  },
  {
    id: "created_at",
    accessorKey: "created_at",
    header: "Created at",
    meta: { width: "170px" },
    cell: ({ row }: { row: { original: Guardian } }) =>
      row.original.created_at
        ? new Date(row.original.created_at).toLocaleDateString()
        : "-",
  },
  {
    id: "updated_at",
    accessorKey: "updated_at",
    header: "Updated at",
    meta: { width: "170px" },
    cell: ({ row }: { row: { original: Guardian } }) =>
      row.original.updated_at
        ? new Date(row.original.updated_at).toLocaleDateString()
        : "-",
  },
];

export function getGuardianId(row: Guardian) {
  return row.id;
}
