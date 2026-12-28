"use client";

import { DropdownMenuItem } from "@/components/ui/dropdown-menu";
import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/shared/data-table";
import type { FilterGroup } from "@/components/shared/data-table/types";

import { invitesColumns, getInviteId } from "../columns";
import { listInvites } from "../api/invites.api";
import type { Invite } from "../api/invites.api";

const inviteFilterGroups: FilterGroup[] = [
  {
    key: "status",
    label: "Status",
    multi: true,
    options: [
      { key: "pending", label: "Pending" },
      { key: "accepted", label: "Accepted" },
      { key: "expired", label: "Expired" },
    ],
  },
];

export function InvitesTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, string | string[]>;
    search: string;
  }) => listInvites({ ...params });

  const renderRowActions = (_context: {
    row: Invite;
    rowId: string;
    refresh: () => void;
  }) => {
    return (
      <>
        <DropdownMenuItem onSelect={() => {}}>View</DropdownMenuItem>
        <DropdownMenuItem onSelect={() => {}}>Rescind</DropdownMenuItem>
      </>
    );
  };

  return (
    <div className="w-full">
      <DataTable<Invite>
        id="invites-table"
        queryKey={["invites"]}
        columns={invitesColumns}
        fetchPage={fetchPage}
        getRowId={getInviteId}
        addUrl="/invites/add"
        initialSorting={[{ id: "created_at", desc: true }]}
        initialFilters={{}}
        initialSearch=""
        filterGroups={inviteFilterGroups}
        pageSize={20}
        enableRowSelection
        enableVirtualization
        renderRowActions={renderRowActions}
      />
    </div>
  );
}
