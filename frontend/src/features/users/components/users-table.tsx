"use client";

import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/shared/data-table";
import type { DataTableBulkActionContext } from "@/components/shared/data-table/types";
import { usersColumns, getUserId } from "../columns";
import { userFilters } from "../filters";
import { listUsers } from "../api/users.api";
import type { User } from "../types";

interface UsersTableProps {
  /**
   * Optional initial role filter. When set, the table is pre-filtered to show
   * only users with this role (e.g. "teacher", "admin", "owner", "viewer").
   */
  roleFilter?: User["role"];
}

export function UsersTable({ roleFilter }: UsersTableProps = {}) {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    search?: string;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, unknown>;
  }) => listUsers(params);

  const renderRowActions = (_context: {
    row: User;
    rowId: string;
    refresh: () => void;
  }) => {
    return null;
  };

  const renderBulkActions = (context: DataTableBulkActionContext) => {
    return (
      <div className="flex flex-col gap-2 sm:flex-row sm:justify-end">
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
      <DataTable<User>
        id="users-table"
        queryKey={["users"]}
        columns={usersColumns}
        fetchPage={fetchPage}
        getRowId={getUserId}
        initialFilters={{
          status: [],
          role: roleFilter ? [roleFilter] : [],
        }}
        initialSorting={[{ id: "created_at", desc: true }]}
        filters={userFilters}
        pageSize={20}
        enableRowSelection
        enableVirtualization
        renderBulkActions={renderBulkActions}
        renderRowActions={renderRowActions}
        addUrl="/users/add"
      />
    </div>
  );
}
