"use client";

import { DataTable } from "@/components/shared/data-table";
import type { DataTableBulkActionContext } from "@/components/shared/data-table/types";
import { listParents } from "../api/parents.api";
import { parentKeys } from "../api/parents.keys";
import type { Parent } from "../api/parents.api";
import { parentsColumns, getParentId } from "../parents-columns";

export function ParentsTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    search?: string;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, unknown>;
  }) => listParents(params);

  const renderRowActions = (_context: {
    row: Parent;
    rowId: string;
    refresh: () => void;
  }) => {
    return null;
  };

  return (
    <div className="w-full">
      <DataTable<Parent>
        id="parents-table"
        queryKey={parentKeys.list()}
        columns={parentsColumns}
        fetchPage={fetchPage}
        getRowId={getParentId}
        pageSize={20}
        enableVirtualization
        renderRowActions={renderRowActions}
      />
    </div>
  );
}
