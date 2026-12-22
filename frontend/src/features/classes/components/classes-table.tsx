"use client";

import { DropdownMenuItem } from "@/components/ui/dropdown-menu";
import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/shared/data-table";
import type { DataTableBulkActionContext } from "@/components/shared/data-table/types";
import { listClasses } from "../api/classes.api";
import { classKeys } from "../api/classes.keys";
import type { Class } from "../api/classes.api";

export function ClassesTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    search?: string;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, unknown>;
  }) => listClasses(params);

  const renderRowActions = (_context: {
    row: Class;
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
      <DataTable<Class>
        id="classes-table"
        queryKey={classKeys.classes()}
        columns={[]}
        fetchPage={fetchPage}
        getRowId={(row) => row.id}
        addUrl="/classes/add"
        pageSize={20}
        enableVirtualization
        renderRowActions={renderRowActions}
      />
    </div>
  );
}
