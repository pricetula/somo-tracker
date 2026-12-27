import type { DataTableFilter } from "@/components/shared/data-table/types";

export const studentFilters: DataTableFilter[] = [
  {
    id: "status",
    label: "Status",
    options: [
      { label: "All", value: "" },
      { label: "Active", value: "active" },
      { label: "Inactive", value: "inactive" },
      { label: "Graduated", value: "graduated" },
    ],
  },
];
