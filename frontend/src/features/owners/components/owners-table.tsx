"use client";

import { DataTable } from "@/components/shared/data-table";
import type { DataTableBulkActionContext } from "@/components/shared/data-table/types";
import { listOwners } from "../api/owner.api";
import { ownerKeys } from "../api/owner.keys";
import type { Owner } from "../api/owner.api";

export function OwnersTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    search?: string;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, unknown>;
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
        columns={[]}
        fetchPage={fetchPage}
        getRowId={(row) => row.id}
        pageSize={20}
        enableVirtualization
        renderRowActions={renderRowActions}
      />
    </div>
  );
}
