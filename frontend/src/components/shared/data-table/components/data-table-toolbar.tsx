"use client";

import Link from "next/link";
import { useCallback, useRef, useState, useEffect } from "react";
import { cn } from "@/lib/utils";
import { Input } from "@/components/ui/input";
import { Button, buttonVariants } from "@/components/ui/button";
import { Search, Plus } from "lucide-react";
import type { DataTableFilter, DataTableFilterCondition } from "../types";
import { FilterPill } from "./data-table-filter-pill";
import { DataTableFilterBuilder } from "./data-table-filter-builder";

interface DataTableToolbarProps {
  id: string;
  search: string;
  setSearch: (value: string) => void;
  filters?: DataTableFilter[];
  filterConditions?: DataTableFilterCondition[];
  onFilterConditionsChange?: (conditions: DataTableFilterCondition[]) => void;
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
  filters: filtersProp = [],
  filterConditions: filterConditionsProp = [],
  onFilterConditionsChange: onFilterConditionsChangeProp = () => {},
  isLoading = false,
  debounceMs = 300,
  addUrl,
}: DataTableToolbarProps) {
  const [searchInput, setSearchInput] = useState(search);
  const searchTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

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

  const handleRemoveCondition = useCallback(
    (fieldId: string) => {
      onFilterConditionsChangeProp(
        filterConditionsProp.filter((c) => c.fieldId !== fieldId),
      );
    },
    [filterConditionsProp, onFilterConditionsChangeProp],
  );

  const searchId = `${id}-search`;

  const hasFilters = filtersProp.length > 0;
  const hasActiveFilters = filterConditionsProp.length > 0;

  return (
    <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 border-b border-background pb-2">
      <div className="flex items-center gap-2">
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

        {hasActiveFilters && (
          <span className="flex items-center gap-1 shrink-0">
            {filterConditionsProp.map((condition) => {
              const filter = filtersProp.find((f) => f.id === condition.fieldId);
              if (!filter) return null;
              return (
                <FilterPill
                  key={condition.fieldId}
                  condition={condition}
                  filter={filter}
                  onRemove={() => handleRemoveCondition(condition.fieldId)}
                />
              );
            })}
            <Button
              variant="outline"
              size="xs"
              onClick={() => onFilterConditionsChangeProp([])}
              className="text-xs shrink-0"
              aria-label="Clear filters"
            >
              Clear all
            </Button>
          </span>
        )}

        {hasFilters && (
          <DataTableFilterBuilder
            filters={filtersProp}
            conditions={filterConditionsProp}
            onChange={onFilterConditionsChangeProp}
          />
        )}
      </div>

      <div className="flex items-center gap-2 flex-wrap shrink-0">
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
