"use client";

import { DataTable } from "@/components/shared/data-table";
import { listOwners } from "../api/owner.api";
import { ownerKeys } from "../api/owner.keys";
import type { Owner } from "../api/owner.api";
import { ownersColumns, getOwnerId } from "../columns";
import type { FilterGroup } from "@/components/shared/data-table/types";

const ownerFilterGroups: FilterGroup[] = [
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
    ],
  },
];

export function OwnersTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, string | string[]>;
    search: string;
  }) => listOwners(params);

  const renderRowActions = (_context: {
    row: Owner;
    rowId: string;
    refresh: () => void;
  }) => {
    return null;
  };

  return (
    <div className="w-full">
      <DataTable<Owner>
        id="owners-table"
        queryKey={ownerKeys.list()}
        columns={ownersColumns}
        fetchPage={fetchPage}
        getRowId={getOwnerId}
        addUrl="/invites/add?role=owner"
        pageSize={20}
        initialFilters={{}}
        initialSearch=""
        filterGroups={ownerFilterGroups}
        enableVirtualization
        renderRowActions={renderRowActions}
      />
    </div>
  );
}
