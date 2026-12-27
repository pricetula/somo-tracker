import type { ColumnDef } from "@tanstack/react-table";
import type { SchoolSubjectWithLevel } from "./types/subjects";

export const subjectColumns: ColumnDef<any, SchoolSubjectWithLevel, unknown>[] = [
  {
    accessorKey: "code",
    header: "Code",
    cell: ({ row }: { row: { original: SchoolSubjectWithLevel } }) => (
      <span className="font-mono text-sm">{row.original.code}</span>
    ),
  },
  {
    accessorKey: "name",
    header: "Name",
    cell: ({ row }: { row: { original: SchoolSubjectWithLevel } }) => (
      <span className="font-medium">{row.original.name}</span>
    ),
  },
  {
    accessorKey: "levelName",
    header: "Education Level",
    cell: ({ row }: { row: { original: SchoolSubjectWithLevel } }) => (
      <span className="text-sm text-muted-foreground">{row.original.levelName}</span>
    ),
  },
  {
    accessorKey: "isCompulsory",
    header: "Compulsory",
    cell: ({ row }: { row: { original: SchoolSubjectWithLevel } }) => {
      const isCompulsory = row.original.isCompulsory;
      return (
        <span className="inline-flex items-center gap-1">
          {isCompulsory ? (
            <span className="text-green-600 dark:text-green-400">✓</span>
          ) : (
            <span className="text-red-600 dark:text-red-400">✗</span>
          )}
          <span className="text-sm">{isCompulsory ? "Yes" : "No"}</span>
        </span>
      );
    },
  },
  {
    accessorKey: "isActive",
    header: "Active",
    cell: ({ row }: { row: { original: SchoolSubjectWithLevel } }) => {
      const isActive = row.original.isActive;
      return (
        <span className="inline-flex items-center gap-1">
          {isActive ? (
            <span className="text-green-600 dark:text-green-400">●</span>
          ) : (
            <span className="text-gray-400 dark:text-gray-600">●</span>
          )}
          <span className="text-sm">{isActive ? "Active" : "Inactive"}</span>
        </span>
      );
    },
  },
  {
    accessorKey: "createdAt",
    header: "Created",
    cell: ({ row }: { row: { original: SchoolSubjectWithLevel } }) => {
      const date = row.original.createdAt;
      return (
        <span className="text-sm text-muted-foreground">
          {date ? new Date(date).toLocaleDateString() : "—"}
        </span>
      );
    },
  },
];

export function getSubjectId(row: SchoolSubjectWithLevel): string {
  return row.id;
}