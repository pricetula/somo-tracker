"use client";

import { DataTable } from "@/components/shared/data-table";
import type { DataTableBulkActionContext } from "@/components/shared/data-table/types";
import { listViewers } from "../api/viewer.api";
import { viewerKeys } from "../api/viewer.keys";
import type { Viewer } from "../api/viewer.api";

export function ViewersTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    search?: string;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, unknown>;
  }) => listViewers(params);

  const renderRowActions = (_context: {
    row: Viewer;
    rowId: string;
    refresh: () => void;
  }) => {
    return null;
  };

  return (
    <div className="w-full">
      <DataTable<Viewer>
        id="viewers-table"
        queryKey={viewerKeys.list()}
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
