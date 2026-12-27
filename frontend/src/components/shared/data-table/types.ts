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

export interface DataTableProps<T extends RowData> {
  id: string;

  queryKey: QueryKey;

  columns: ColumnDef<any, T, unknown>[];

  fetchPage: (params: {
    cursor: string | null;
    limit: number;
    sorting: SortingState;
  }) => Promise<DataTablePage<T>>;

  getRowId: (row: T) => string;

  pageSize?: number;

  initialSorting?: SortingState;

  renderRowActions?: (context: DataTableRowActionContext<T>) => React.ReactNode;

  onDelete?: (ids: string[]) => Promise<BulkDeleteResult>;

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
