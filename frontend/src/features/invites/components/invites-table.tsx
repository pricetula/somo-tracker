"use client";

import { DropdownMenuItem } from "@/components/ui/dropdown-menu";
import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/shared/data-table";
import type { DataTableBulkActionContext } from "@/components/shared/data-table/types";
import { invitesColumns, getInviteId } from "../columns";
import { inviteFilters } from "../filters";
import { listInvites } from "../api/invites.api";
import type { Invite } from "../api/invites.api";

export function InvitesTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    search?: string;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, unknown>;
  }) => listInvites(params);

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

  const renderBulkActions = (context: DataTableBulkActionContext) => {
    return (
      <div className="flex flex-col gap-2 sm:flex-row sm:justify-end">
        <Button
          variant="destructive"
          size="sm"
          onClick={() => {
            // Handled by the shared delete flow
          }}
        >
          Rescind {context.selectedCount}
        </Button>
        <Button variant="outline" size="sm" onClick={context.clearSelection}>
          Clear selection
        </Button>
        <Button variant="outline" size="sm" onClick={context.refresh}>
          Refresh
        </Button>
      </div>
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
        initialFilters={{ status: [] }}
        initialSorting={[{ id: "created_at", desc: true }]}
        filters={inviteFilters}
        pageSize={20}
        enableRowSelection
        enableVirtualization
        renderBulkActions={renderBulkActions}
        renderRowActions={renderRowActions}
      />
    </div>
  );
}
