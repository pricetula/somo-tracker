import type { DataTableFilter } from "@/components/shared/data-table/types";

export const inviteFilters: DataTableFilter[] = [
  {
    id: "status",
    label: "Status",
    options: [
      { label: "All", value: "" },
      { label: "Pending", value: "pending" },
      { label: "Accepted", value: "accepted" },
      { label: "Rescinded", value: "rescinded" },
      { label: "Expired", value: "expired" },
    ],
  },
];
