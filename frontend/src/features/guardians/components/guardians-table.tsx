"use client";

import { DataTable } from "@/components/shared/data-table";
import type { DataTableBulkActionContext } from "@/components/shared/data-table/types";
import { listGuardians } from "../api/guardians.api";
import { guardianKeys } from "../api/guardians.keys";
import type { Guardian } from "../api/guardians.api";
import { guardiansColumns, getGuardianId } from "../guardians-columns";

export function GuardiansTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    search?: string;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, unknown>;
  }) => listGuardians(params);

  const renderRowActions = (_context: {
    row: Guardian;
    rowId: string;
    refresh: () => void;
  }) => {
    return null;
  };

  return (
    <div className="w-full">
      <DataTable<Guardian>
        id="guardians-table"
        queryKey={guardianKeys.list()}
        columns={guardiansColumns}
        fetchPage={fetchPage}
        getRowId={getGuardianId}
        addUrl="/invites/add?role=guardian"
        pageSize={20}
        enableVirtualization
        renderRowActions={renderRowActions}
      />
    </div>
  );
}
