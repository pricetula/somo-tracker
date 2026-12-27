import type { DataTableFilter } from "@/components/shared/data-table/types";

export const studentFilters: DataTableFilter[] = [
  {
    id: "status",
    label: "Status",
    type: "multi-select",
    placeholder: "All statuses",
    options: [
      { label: "Active", value: "active" },
      { label: "Inactive", value: "inactive" },
      { label: "Graduated", value: "graduated" },
    ],
  },
];

/**
 * Example of a menu-driven filter. The `menu` config renders a DropdownMenu and
 * supports three node types:
 *
 * - `item`        — a simple selectable option
 * - `group`       — a labelled group of items (with an optional separator)
 * - `submenu`     — a nested fly-out menu of items / groups
 *
 * Wire it up by adding a filter with `type: "menu"` and a `menu` array to the
 * `filters` prop of `DataTable`; the toolbar renders it via `DataTableFilterMenu`.
 */
export const studentMenuFilterExample: DataTableFilter = {
  id: "department",
  label: "Department",
  type: "menu",
  placeholder: "All departments",
  menu: [
    // Simple menu options.
    { type: "item", label: "All", value: "all" },
    { type: "item", label: "None", value: "none" },
    // Grouped menu options.
    {
      type: "group",
      label: "Arts",
      items: [
        { type: "item", label: "Music", value: "dept-music" },
        { type: "item", label: "Drama", value: "dept-drama" },
        { type: "item", label: "Visual Arts", value: "dept-visual-arts" },
      ],
    },
    {
      type: "group",
      label: "Sciences",
      items: [
        { type: "item", label: "Biology", value: "dept-biology" },
        { type: "item", label: "Chemistry", value: "dept-chemistry" },
        { type: "item", label: "Physics", value: "dept-physics" },
      ],
    },
    // Sub menu (nested fly-out).
    {
      type: "submenu",
      label: "Year level",
      items: [
        { type: "item", label: "Year 7", value: "yr-7" },
        { type: "item", label: "Year 8", value: "yr-8" },
        {
          type: "submenu",
          label: "Senior",
          items: [
            { type: "item", label: "Year 11", value: "yr-11" },
            { type: "item", label: "Year 12", value: "yr-12" },
          ],
        },
      ],
    },
  ],
};
