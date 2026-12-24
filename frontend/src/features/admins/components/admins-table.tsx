"use client";

import { DataTable } from "@/components/shared/data-table";
import type { DataTableBulkActionContext } from "@/components/shared/data-table/types";
import { listAdmins } from "../api/admin.api";
import { adminKeys } from "../api/admin.keys";
import type { Admin } from "../api/admin.api";
import { adminsColumns, getAdminId } from "../admins-columns";

export function AdminsTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    search?: string;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, unknown>;
  }) => listAdmins(params);

  const renderRowActions = (_context: {
    row: Admin;
    rowId: string;
    refresh: () => void;
  }) => {
    return null;
  };

  return (
    <div className="w-full">
      <DataTable<Admin>
        id="admins-table"
        queryKey={adminKeys.list()}
        columns={adminsColumns}
        fetchPage={fetchPage}
        getRowId={getAdminId}
        addUrl="/invites/add?role=admin"
        pageSize={20}
        enableVirtualization
        renderRowActions={renderRowActions}
      />
    </div>
  );
}
