"use client";

import { DropdownMenuItem } from "@/components/ui/dropdown-menu";
import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/shared/data-table";
import type { DataTableBulkActionContext } from "@/components/shared/data-table/types";
import { listGuardians } from "../api/guardians.api";
import { guardianKeys } from "../api/guardians.keys";
import type { Guardian } from "../api/guardians.api";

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
    return (
      <>
        <DropdownMenuItem onSelect={() => {}}>View</DropdownMenuItem>
        <DropdownMenuItem onSelect={() => {}}>Edit</DropdownMenuItem>
        <DropdownMenuItem onSelect={() => {}}>Deactivate</DropdownMenuItem>
      </>
    );
  };

  return (
    <div className="w-full">
      <DataTable<Guardian>
        id="guardians-table"
        queryKey={guardianKeys.list()}
        columns={[]}
        fetchPage={fetchPage}
        getRowId={(row) => row.id}
        addUrl="/guardians/add"
        pageSize={20}
        enableVirtualization
        renderRowActions={renderRowActions}
      />
    </div>
  );
}
