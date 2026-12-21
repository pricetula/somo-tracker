"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { useToastManager } from "@/components/ui/toast";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";

import { useDataTable } from "../hooks/use-data-table";
import { DataTableToolbar } from "./data-table-toolbar";
import { DataTableHeader } from "./data-table-header";
import { DataTableBody } from "./data-table-body";
import { DataTableEmpty } from "./data-table-empty";
import { DataTableError } from "./data-table-error";
import { DataTableSelectionSheet } from "./data-table-selection-sheet";
import { DataTableDeleteDialog } from "./data-table-delete-dialog";
import type { DataTableProps } from "../types";
import type { RowData } from "@tanstack/react-table";

export function DataTable<T extends RowData>({
  id,
  queryKey,
  columns,
  fetchPage,
  getRowId,
  pageSize,
  initialFilters,
  initialSorting,
  filters: filterConfig = [],
  renderBulkActions,
  renderRowActions,
  onDelete,
  enableRowSelection = false,
  enableVirtualization = true,
  onRowClick,
  addUrl,
}: DataTableProps<T>) {
  const {
    query,
    allRows,
    totalRowCount,
    isInitialLoading,
    isLoadingMore,
    error,
    hasMorePages,
    loadMore,
    search,
    setSearch,
    sorting,
    setSorting,
    filters,
    setFilters,
    selectedIds,
    selectedCount,
    someRowsSelected,
    allRowsSelected,
    toggleRowSelection,
    toggleSelectAll,
    virtualizer,
    virtualRows,
    scrollRef,
    deleteMutation,
    isDeleting,
    refresh,
    allColumnWidths,
    selectionColumnWidth,
    actionsColumnWidth,
  } = useDataTable<T>({
    id,
    queryKey,
    columns,
    fetchPage,
    getRowId,
    pageSize,
    initialFilters,
    initialSorting,
    enableRowSelection,
    enableVirtualization,
    onDelete,
    renderRowActions,
    onRowClick,
  });

  const sentinelRef = useRef<HTMLDivElement | null>(null);
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [deleteIds, setDeleteIds] = useState<string[]>([]);
  const deleteDialogOpenRef = useRef(deleteDialogOpen);
  const toast = useToastManager();

  // Kept for backwards-compat with any external scroll observers; the primary
  // pagination trigger is now the explicit "Load more" button.
  useEffect(() => {
    const el = sentinelRef.current;
    if (!el) return undefined;
    const observer = new IntersectionObserver(
      (entries) => {
        if (
          entries[0].isIntersecting &&
          hasMorePages &&
          !isLoadingMore &&
          !query.isFetching
        ) {
          loadMore();
        }
      },
      { threshold: 0.5 },
    );
    observer.observe(el);
    return () => observer.disconnect();
  }, [hasMorePages, isLoadingMore, query.isFetching, loadMore]);

  const handleToggleSelectAll = useCallback(
    (checked: boolean) => {
      toggleSelectAll(checked);
    },
    [toggleSelectAll],
  );

  const handleDelete = useCallback(() => {
    setDeleteIds(Array.from(selectedIds));
    setDeleteDialogOpen(true);
    toggleSelectAll(false);
  }, [selectedIds, toggleSelectAll]);

  const handleConfirmDelete = useCallback(
    (ids: string[]) => {
      if (ids.length === 0 || !onDelete) return;
      deleteMutation.mutate(ids);
    },
    [onDelete, deleteMutation],
  );

  // Deletion outcome toasts.
  useEffect(() => {
    if (!deleteMutation.isSuccess) return;
    const { deletedIds, failed } = deleteMutation.data ?? {
      deletedIds: [],
      failed: [],
    };
    if (deletedIds.length) {
      toast.add({
        title: "Deleted",
        description: `${deletedIds.length} record(s) deleted.`,
        type: "success",
      });
    }
    if (failed.length) {
      toast.add({
        title: "Some deletions failed",
        description: `${failed.length} record(s) could not be deleted and remain selected.`,
        type: "error",
      });
    }
  }, [deleteMutation, toast]);

  useEffect(() => {
    if (deleteMutation.isError) {
      toast.add({
        title: "Deletion failed",
        description: "Failed to delete records.",
        type: "error",
      });
    }
  }, [deleteMutation.isError, toast]);

  // Close the confirmation dialog once a deletion completes.
  useEffect(() => {
    if (deleteMutation.isSuccess && deleteDialogOpenRef.current) {
      deleteDialogOpenRef.current = false;
      setDeleteDialogOpen(false);
      setDeleteIds([]);
    }
    if (!deleteMutation.isSuccess && !deleteMutation.isPending) {
      deleteDialogOpenRef.current = deleteDialogOpen;
    }
  }, [deleteMutation.isSuccess, deleteMutation.isPending, deleteDialogOpen]);

  if (error) {
    return <DataTableError error={error} retry={query.refetch} />;
  }

  return (
    <div className="relative flex flex-col h-full border border-background rounded-md bg-background">
      <DataTableToolbar
        id={id}
        search={search}
        setSearch={setSearch}
        filters={filterConfig}
        filterValues={filters}
        onFilterChange={setFilters}
        isLoading={isLoadingMore}
        addUrl={addUrl}
      />
      <div
        ref={(el) => {
          scrollRef.current = el;
        }}
        className="flex-1 overflow-auto min-h-0 border border-border rounded-b-md [&_::-webkit-scrollbar]:h-2 [&_::-webkit-scrollbar]:w-2 [&_::-webkit-scrollbar-track]:bg-background [&_::-webkit-scrollbar-thumb]:bg-border [&_::-webkit-scrollbar-thumb:hover]:bg-border/60 [&_::-webkit-scrollbar-thumb]:rounded-full"
        style={{ maxHeight: "calc(100dvh - 16rem)" }}
      >
        <DataTableHeader
          columns={columns as any}
          sorting={sorting}
          setSorting={setSorting}
          enableRowSelection={enableRowSelection}
          someRowsSelected={someRowsSelected}
          allRowsSelected={allRowsSelected}
          onToggleSelectAll={handleToggleSelectAll}
          columnWidths={allColumnWidths}
          selectionColumnWidth={selectionColumnWidth}
          actionsColumnWidth={actionsColumnWidth}
          renderRowActions={!!renderRowActions}
        />
        {isInitialLoading || isLoadingMore || allRows.length > 0 ? (
          <DataTableBody
            columns={columns as any}
            virtualRows={virtualRows}
            allRows={allRows}
            getRowId={getRowId}
            enableRowSelection={enableRowSelection}
            virtualized={enableVirtualization}
            selectedIds={selectedIds}
            onToggleRowSelection={toggleRowSelection}
            renderRowActions={renderRowActions}
            columnWidths={allColumnWidths}
            selectionColumnWidth={selectionColumnWidth}
            actionsColumnWidth={actionsColumnWidth}
            refresh={refresh}
            onRowClick={onRowClick}
            isLoadingMore={isInitialLoading || isLoadingMore}
          />
        ) : (
          <DataTableEmpty />
        )}
        {hasMorePages && (
          <div className="flex justify-center items-center p-4">
            <Button
              onClick={loadMore}
              disabled={isLoadingMore}
              variant="outline"
            >
              {isLoadingMore ? (
                <span className="flex gap-2">
                  <Spinner /> Fetching
                </span>
              ) : (
                <span>Load more</span>
              )}
            </Button>
          </div>
        )}
      </div>

      {enableRowSelection && someRowsSelected && (
        <DataTableSelectionSheet
          open={true}
          onDelete={handleDelete}
          onClearSelection={() => toggleSelectAll(false)}
          onClose={() => toggleSelectAll(false)}
        />
      )}

      <DataTableDeleteDialog
        open={deleteDialogOpen}
        onOpenChange={setDeleteDialogOpen}
        ids={deleteIds}
        onConfirm={handleConfirmDelete}
        deleting={isDeleting}
      />
    </div>
  );
}
