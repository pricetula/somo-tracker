"use client";

import Link from "next/link";
import { useCallback, useRef, useState, useEffect, useMemo } from "react";
import { cn } from "@/lib/utils";
import { Input } from "@/components/ui/input";
import { Button, buttonVariants } from "@/components/ui/button";
import { Plus, Search, X } from "lucide-react";
import { DataTableFilterChip } from "./data-table-filter-chip";
import { DataTableAddFilterDropdown } from "./data-table-add-filter-dropdown";
import type { DataTableFilter } from "../types";

interface DataTableToolbarProps {
  id: string;
  search: string;
  setSearch: (value: string) => void;
  filters: DataTableFilter[];
  filterValues: Record<string, unknown>;
  onFilterChange: (values: Record<string, unknown>) => void;
  isLoading?: boolean;
  debounceMs?: number;
  /**
   * Optional URL for an "Add" action. When provided, a link button (+) is
   * rendered that navigates to this URL on click.
   */
  addUrl?: string;
}

export function DataTableToolbar({
  id,
  search,
  setSearch,
  filters,
  filterValues,
  onFilterChange,
  isLoading = false,
  debounceMs = 300,
  addUrl,
}: DataTableToolbarProps) {
  const [searchInput, setSearchInput] = useState(search);
  const searchTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  // Track which filters have been explicitly configured by the user (added via
  // the + button), even if they currently have no value selected. These show as
  // chips so the user can click them to pick a value.
  const [configuredFilterIds, setConfiguredFilterIds] = useState<Set<string>>(
    new Set(),
  );

  // Clear pending debounce timers on unmount.
  useEffect(() => {
    return () => {
      if (searchTimerRef.current) clearTimeout(searchTimerRef.current);
    };
  }, []);

  const handleSearchChange = useCallback(
    (value: string) => {
      setSearchInput(value);
      if (searchTimerRef.current) clearTimeout(searchTimerRef.current);
      searchTimerRef.current = setTimeout(() => {
        setSearch(value);
      }, debounceMs);
    },
    [setSearch, debounceMs],
  );

  /**
   * Filter changes are applied immediately (no shared debounce timer) so that
   * updating one filter never cancels a pending update for another filter.
   * Search retains its debounce to avoid excessive server requests.
   */
  const handleFilterChange = useCallback(
    (id: string, value: unknown) => {
      const hasValue =
        Array.isArray(value)
          ? value.length > 0
          : typeof value === "string" && value.length > 0;
      setConfiguredFilterIds((prev) => {
        const next = new Set(prev);
        if (hasValue) next.add(id);
        else next.delete(id);
        return next;
      });
      onFilterChange({ ...filterValues, [id]: value });
    },
    [filterValues, onFilterChange],
  );

  const handleRemoveFilter = useCallback(
    (id: string) => {
      setConfiguredFilterIds((prev) => {
        const next = new Set(prev);
        next.delete(id);
        return next;
      });
      const { [id]: _removed, ...rest } = filterValues;
      onFilterChange(rest);
    },
    [filterValues, onFilterChange],
  );

  const handleClearFilters = useCallback(() => {
    setConfiguredFilterIds(new Set());
    onFilterChange({});
  }, [onFilterChange]);

  const handleAddFilter = useCallback(
    (filterId: string) => {
      const filter = filters.find((f) => f.id === filterId);
      if (!filter) return;
      const initialValue =
        filter.type === "multi-select" ? [] : "";
      const hasInitialValue =
        filter.type === "multi-select"
          ? initialValue.length > 0
          : typeof initialValue === "string" && initialValue.length > 0;
      setConfiguredFilterIds((prev) => {
        const next = new Set(prev);
        if (hasInitialValue) next.add(filterId);
        return next;
      });
      onFilterChange({ ...filterValues, [filterId]: initialValue });
    },
    [filterValues, filters, onFilterChange],
  );

  // Filters that should render as chips: either they have a non-empty value,
  // or they have been explicitly configured by the user (even with empty value).
  const chipFilters = useMemo(
    () =>
      filters.filter((filter) => {
        const isConfigured = configuredFilterIds.has(filter.id);
        if (isConfigured) return true;
        const value = filterValues[filter.id];
        if (Array.isArray(value)) return value.length > 0;
        if (value === undefined || value === null) return false;
        return String(value).length > 0;
      }),
    [filters, filterValues, configuredFilterIds],
  );

  // Filters that are defined but not yet configured → available to add.
  const availableFilters = useMemo(
    () =>
      filters.filter((filter) => !configuredFilterIds.has(filter.id)),
    [filters, configuredFilterIds],
  );

  const hasActiveFilters = chipFilters.length > 0;

  const searchId = `${id}-search`;

  return (
    <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 border-b border-background pb-2">
      <label
        id={searchId}
        className="flex items-center gap-1 rounded-md border border-input px-2 focus-within:ring-2 focus-within:ring-ring/30"
      >
        <Search className="size-4" />
        <Input
          id={searchId}
          value={searchInput}
          onChange={(e) => handleSearchChange(e.target.value)}
          placeholder="Search…"
          disabled={isLoading}
          style={{ background: "transparent" }}
          className="border-0 outline-none ring-0 focus-visible:ring-0 focus-visible:ring-offset-0 focus-visible:outline-none h-6 text-xs"
        />
      </label>

      <div className="flex items-center gap-2 flex-wrap">
        {chipFilters.map((filter) => {
          const value = filterValues[filter.id];
          return (
            <DataTableFilterChip
              key={filter.id}
              filter={filter}
              value={value}
              onChange={(next) =>
                handleFilterChange(filter.id, next)
              }
              onRemove={() => handleRemoveFilter(filter.id)}
            />
          );
        })}

        {hasActiveFilters && (
          <Button
            variant="outline"
            size="xs"
            onClick={handleClearFilters}
            className="text-xs flex items-center gap-1 shrink-0"
            aria-label="Clear filters"
          >
            <X className="size-3.5" />
          </Button>
        )}

        <DataTableAddFilterDropdown
          availableFilters={availableFilters}
          onAddFilter={handleAddFilter}
        />

        {addUrl && (
          <Link
            href={addUrl}
            className={cn(
              buttonVariants({ variant: "default", size: "xs" }),
              "flex items-center gap-1.5 shrink-0",
            )}
          >
            <Plus className="size-3.5" />
            Add
          </Link>
        )}
      </div>
    </div>
  );
}
