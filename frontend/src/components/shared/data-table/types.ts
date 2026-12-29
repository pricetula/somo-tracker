import type { ColumnDef, RowData, SortingState } from "@tanstack/react-table";
import type { QueryKey } from "@tanstack/react-query";

/**
 * ADR-0027: Reusable Server-Driven DataTable
 *
 * Shared type contract. The component is generic over the record type T so the
 * same component can render students, teachers, classes, fees, etc.
 */

export interface DataTablePage<T> {
  data: T[];
  nextCursor: string | null;
  hasMore: boolean;
}

export interface DataTableRowActionContext<T> {
  row: T;
  rowId: string;
  refresh: () => void;
}

export interface BulkDeleteResult {
  deletedIds: string[];
  failed: {
    id: string;
    code?: string;
    message: string;
  }[];
}

export interface FilterOption {
  key: string;
  label: string;
  icon?: React.ReactNode;
  items?: FilterOption[];
}

export interface FilterGroup {
  key: string;
  label: string;
  icon?: React.ReactNode;
  /**
   * When true, multiple options within the group can be selected (checkboxes).
   * When false, only one option can be selected at a time.
   * @default true
   */
  multi?: boolean;
  options: FilterOption[];
}

export interface DataTableProps<T extends RowData> {
  id: string;

  queryKey: QueryKey;

  columns: ColumnDef<any, T, unknown>[];

  fetchPage: (params: {
    cursor: string | null;
    limit: number;
    sorting: SortingState;
    filters: Record<string, string | string[]>;
    search: string;
  }) => Promise<DataTablePage<T>>;

  getRowId: (row: T) => string;

  pageSize?: number;

  initialSorting?: SortingState;

  initialFilters?: Record<string, string | string[]>;

  initialSearch?: string;

  filterGroups?: FilterGroup[];

  renderRowActions?: (context: DataTableRowActionContext<T>) => React.ReactNode;

  onDelete?: (ids: string[]) => Promise<BulkDeleteResult>;

  /**
   * Optional callback fired after a successful bulk deletion. Receives the
   * deletion result with deleted and failed IDs.
   */
  onDeleteSuccess?: (result: BulkDeleteResult) => void;

  /**
   * Optional callback fired when a bulk deletion errors. Receives the error.
   */
  onDeleteError?: (error: Error) => void;

  /**
   * Optional row click handler. Not triggered when clicking the selection
   * checkbox or the row actions dropdown.
   */
  onRowClick?: (row: T, rowId: string) => void;

  /**
   * Optional URL for an "Add" action. When provided, a link button (+) is
   rendered in the toolbar that navigates to this URL on click.
   */
  addUrl?: string;

  enableRowSelection?: boolean;

  enableVirtualization?: boolean;
}
