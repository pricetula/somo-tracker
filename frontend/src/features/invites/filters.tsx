import type { DataTableFilter } from "@/components/shared/data-table/types";

export const inviteFilters: DataTableFilter[] = [
  {
    id: "status",
    label: "Status",
    type: "multi-select",
    placeholder: "All statuses",
    options: [
      { label: "Pending", value: "pending" },
      { label: "Accepted", value: "accepted" },
      { label: "Rescinded", value: "rescinded" },
      { label: "Expired", value: "expired" },
    ],
  },
];
