"use client";

import { DataTable } from "@/components/shared/data-table";
import { listAdmins } from "../api/admin.api";
import { adminKeys } from "../api/admin.keys";
import type { Admin } from "../api/admin.api";
import { adminsColumns, getAdminId } from "../admins-columns";
import type { FilterGroup } from "@/components/shared/data-table/types";

const adminFilterGroups: FilterGroup[] = [
  {
    key: "status",
    label: "Status",
    multi: true,
    options: [
      { key: "active", label: "Active" },
      { key: "inactive", label: "Inactive" },
    ],
  },
  {
    key: "role",
    label: "Role",
    multi: true,
    options: [
      { key: "owner", label: "Owner" },
      { key: "admin", label: "Admin" },
      { key: "guardian", label: "Guardian" },
    ],
  },
];

export function AdminsTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, string | string[]>;
    search: string;
  }) => listAdmins({ ...params });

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
        initialSorting={[{ id: "created_at", desc: true }]}
        initialFilters={{}}
        initialSearch=""
        filterGroups={adminFilterGroups}
        enableVirtualization
        renderRowActions={renderRowActions}
      />
    </div>
  );
}
