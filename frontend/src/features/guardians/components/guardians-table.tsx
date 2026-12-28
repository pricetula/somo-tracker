"use client";

import { DataTable } from "@/components/shared/data-table";
import { listGuardians } from "../api/guardians.api";
import { guardianKeys } from "../api/guardians.keys";
import type { Guardian } from "../api/guardians.api";
import { guardiansColumns, getGuardianId } from "../guardians-columns";
import type { FilterGroup } from "@/components/shared/data-table/types";

const guardianFilterGroups: FilterGroup[] = [
  {
    key: "relationship",
    label: "Relationship",
    multi: true,
    options: [
      { key: "father", label: "Father" },
      { key: "mother", label: "Mother" },
      { key: "guardian", label: "Guardian" },
      { key: "other", label: "Other" },
    ],
  },
  {
    key: "is_emergency_contact",
    label: "Emergency Contact",
    multi: false,
    options: [
      { key: "true", label: "Yes" },
      { key: "false", label: "No" },
    ],
  },
];

export function GuardiansTable() {
  const fetchPage = async (params: {
    cursor: string | null;
    limit: number;
    sorting: { id: string; desc: boolean }[];
    filters: Record<string, string | string[]>;
    search: string;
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
        initialFilters={{}}
        initialSearch=""
        filterGroups={guardianFilterGroups}
        enableVirtualization
        renderRowActions={renderRowActions}
      />
    </div>
  );
}
