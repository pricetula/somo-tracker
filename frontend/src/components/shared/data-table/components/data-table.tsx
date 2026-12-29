"use client";

import { useCallback, useRef, useState } from "react";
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
import type { DataTableProps, BulkDeleteResult } from "../types";
import type { RowData } from "@tanstack/react-table";

export function DataTable<T extends RowData>({
  id,
  queryKey,
  columns,
  fetchPage,
  getRowId,
  pageSize,
  initialSorting,
  initialFilters,
  initialSearch,
  filterGroups,
  renderRowActions,
  onDelete,
  enableRowSelection = false,
  enableVirtualization = true,
  onRowClick,
  addUrl,
}: DataTableProps<T>) {
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [deleteIds, setDeleteIds] = useState<string[]>([]);
  const deleteDialogOpenRef = useRef(deleteDialogOpen);
  const toast = useToastManager();

  const handleDeleteSuccess = useCallback(
    (result: BulkDeleteResult) => {
      const { deletedIds, failed } = result;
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
      deleteDialogOpenRef.current = false;
      setDeleteDialogOpen(false);
      setDeleteIds([]);
    },
    [toast],
  );

  const handleDeleteError = useCallback(
    (_error: Error) => {
      toast.add({
        title: "Deletion failed",
        description: "Failed to delete records.",
        type: "error",
      });
    },
    [toast],
  );

  const {
    query,
    allRows,
    totalRowCount,
    isInitialLoading,
    isLoadingMore,
    error,
    hasMorePages,
    loadMore,
    sorting,
    setSorting,
    filters,
    setFilters,
    search,
    setSearch,
    selectedIds,
    selectedCount,
    someRowsSelected,
    allRowsSelected,
    toggleRowSelection,
    toggleSelectAll,
    virtualRows,
    deleteMutation,
    isDeleting,
    refresh,
    scrollRef,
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
    initialSorting,
    initialFilters,
    initialSearch,
    enableRowSelection,
    enableVirtualization,
    onDelete,
    onDeleteSuccess: handleDeleteSuccess,
    onDeleteError: handleDeleteError,
    renderRowActions,
    onRowClick,
  });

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

  if (error) {
    return <DataTableError error={error} retry={query.refetch} />;
  }

  return (
    <div className="relative flex flex-col h-full border border-background rounded-md bg-background">
      <DataTableToolbar
        addUrl={addUrl}
        search={search}
        onSearchChange={setSearch}
        filterGroups={filterGroups}
        filters={filters}
        onFiltersChange={setFilters}
      />
      <div
        ref={scrollRef}
        className="flex-1 overflow-auto min-h-0 border border-border rounded-md"
        style={{ maxHeight: "calc(100dvh - 16rem)" }}
      >
        <DataTableHeader
          columns={columns as any}
          sorting={sorting}
          setSorting={setSorting}
          enableRowSelection={enableRowSelection}
          someRowsSelected={someRowsSelected}
          allRowsSelected={allRowsSelected}
          onToggleSelectAll={toggleSelectAll}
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
