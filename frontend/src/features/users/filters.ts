import type { DataTableFilter } from "@/components/shared/data-table/types";

export const userFilters: DataTableFilter[] = [
  {
    id: "status",
    label: "Status",
    type: "multi-select",
    placeholder: "All statuses",
    options: [
      { label: "Active", value: "ACTIVE" },
      { label: "Suspended", value: "SUSPENDED" },
      { label: "Revoked", value: "REVOKED" },
    ],
  },
  {
    id: "role",
    label: "Role",
    type: "multi-select",
    placeholder: "All roles",
    options: [
      { label: "Viewer", value: "viewer" },
      { label: "Teacher", value: "teacher" },
      { label: "Admin", value: "admin" },
      { label: "Owner", value: "owner" },
    ],
  },
];
