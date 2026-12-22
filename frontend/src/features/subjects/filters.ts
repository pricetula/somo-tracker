import type { DataTableFilter } from "@/components/shared/data-table/types";

export const subjectFilters: DataTableFilter[] = [
  {
    id: "code",
    label: "Code",
    type: "select",
    options: [],
    placeholder: "Search by code…",
  },
  {
    id: "name",
    label: "Name",
    type: "select",
    options: [],
    placeholder: "Search by name…",
  },
  {
    id: "levelName",
    label: "Education Level",
    type: "select",
    options: [],
    placeholder: "All levels",
  },
  {
    id: "isCompulsory",
    label: "Compulsory",
    type: "select",
    options: [
      { label: "Yes", value: "true" },
      { label: "No", value: "false" },
    ],
    placeholder: "All",
  },
  {
    id: "isActive",
    label: "Status",
    type: "select",
    options: [
      { label: "Active", value: "true" },
      { label: "Inactive", value: "false" },
    ],
    placeholder: "All",
  },
];