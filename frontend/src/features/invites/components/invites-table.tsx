"use client";

import { DropdownMenuItem } from "@/components/ui/dropdown-menu";
import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/shared/data-table";

import { invitesColumns, getInviteId } from "../columns";
import { listInvites } from "../api/invites.api";
import type { Invite } from "../api/invites.api";

export function InvitesTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    sorting: { id: string; desc: boolean }[];
  }) => listInvites({ ...params, filters: {} });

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
        pageSize={20}
        enableRowSelection
        enableVirtualization
        renderRowActions={renderRowActions}
      />
    </div>
  );
}
