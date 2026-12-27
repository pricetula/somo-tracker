import type { ColumnDef } from "@tanstack/react-table";
import type { Invite } from "./api/invites.api";

export const invitesColumns: ColumnDef<any, Invite, unknown>[] = [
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
    meta: { width: "120px" },
  },
  {
    id: "status",
    accessorKey: "status",
    header: "Status",
    meta: { width: "140px" },
  },
  {
    id: "invited_by",
    accessorKey: "invited_by",
    header: "Invited by",
    meta: { width: "200px" },
    cell: ({ row }: { row: { original: Invite } }) => {
      const invite = row.original;
      return (
        <span>{invite.invited_by_name || invite.invited_by}</span>
      );
    },
  },
  {
    id: "expires_at",
    accessorKey: "expires_at",
    header: "Expires at",
    meta: { width: "170px" },
    cell: ({ row }: { row: { original: Invite } }) =>
      row.original.expires_at
        ? new Date(row.original.expires_at).toLocaleDateString()
        : "-",
  },
  {
    id: "created_at",
    accessorKey: "created_at",
    header: "Created at",
    meta: { width: "170px" },
    cell: ({ row }: { row: { original: Invite } }) =>
      row.original.created_at
        ? new Date(row.original.created_at).toLocaleDateString()
        : "-",
  },
];

export function getInviteId(row: Invite) {
  return row.id;
}
