"use client";

import { DropdownMenuItem } from "@/components/ui/dropdown-menu";
import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/shared/data-table";
import { listClasses } from "../api/classes.api";
import { classKeys } from "../api/classes.keys";
import type { Class } from "../api/classes.api";
import type { FilterGroup } from "@/components/shared/data-table/types";

const classFilterGroups: FilterGroup[] = [
  {
    key: "is_active",
    label: "Status",
    multi: false,
    options: [
      { key: "true", label: "Active" },
      { key: "false", label: "Inactive" },
    ],
  },
];

export function ClassesTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, string | string[]>;
    search: string;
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
        initialFilters={{}}
        initialSearch=""
        filterGroups={classFilterGroups}
        enableVirtualization
        renderRowActions={renderRowActions}
      />
    </div>
  );
}
