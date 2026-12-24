"use client";

import Link from "next/link";
import { useCallback, useRef, useState, useEffect } from "react";
import { cn } from "@/lib/utils";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Button, buttonVariants } from "@/components/ui/button";
import {
  Combobox,
  ComboboxContent,
  ComboboxInput,
  ComboboxItem,
  ComboboxList,
  ComboboxTrigger,
  ComboboxValue,
  ComboboxEmpty,
} from "@/components/ui/combobox";
import { Plus, Search, X } from "lucide-react";
import { DataTableFilterMenu } from "./data-table-filter-menu";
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
  const filterTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  // Clear pending debounce timers on unmount to avoid state updates after
  // navigation / component removal.
  useEffect(() => {
    return () => {
      if (searchTimerRef.current) clearTimeout(searchTimerRef.current);
      if (filterTimerRef.current) clearTimeout(filterTimerRef.current);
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

  const handleFilterChange = useCallback(
    (id: string, value: unknown) => {
      if (filterTimerRef.current) clearTimeout(filterTimerRef.current);
      filterTimerRef.current = setTimeout(() => {
        onFilterChange({ ...filterValues, [id]: value });
      }, debounceMs);
    },
    [filterValues, onFilterChange, debounceMs],
  );

  const handleClearFilters = useCallback(() => {
    if (filterTimerRef.current) clearTimeout(filterTimerRef.current);
    onFilterChange({});
  }, [onFilterChange]);

  const hasFilters = filters.length > 0;

  // A filter is "active" when its value is non-empty.
  const hasActiveFilters = Object.values(filterValues).some((value) => {
    if (Array.isArray(value)) return value.length > 0;
    if (value === undefined || value === null) return false;
    return String(value).length > 0;
  });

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

      <div className="flex items-center gap-2">
        {addUrl && (
          <Link
            href={addUrl}
            className={cn(
              buttonVariants({ variant: "default", size: "default" }),
              "flex items-center gap-2",
            )}
          >
            <Plus className="size-4" />
            Add
          </Link>
        )}

        {hasFilters && (
          <div className="flex items-center gap-2 w-full sm:w-[260px] sm:flex-col sm:items-start">
            {hasActiveFilters && (
              <Button
                variant="outline"
                size="sm"
                onClick={handleClearFilters}
                className="text-xs flex items-center gap-1"
              >
                <X className="size-3.5" /> Clear filters
              </Button>
            )}

            <div className="space-y-2 w-full">
              {filters.map((filter) => {
                const value = filterValues[filter.id];
                const isMulti = filter.type === "multi-select";
                const current = isMulti
                  ? Array.isArray(value)
                    ? value
                    : []
                  : typeof value === "string"
                    ? value
                    : "";

                return (
                  <div key={filter.id} className="space-y-1 w-full">
                    <Label htmlFor={`filter-${filter.id}`} className="text-xs">
                      {filter.label}
                    </Label>
                    {isMulti ? (
                      <Combobox
                        multiple
                        value={current as string[]}
                        onValueChange={(next) =>
                          handleFilterChange(filter.id, next ?? [])
                        }
                      >
                        <ComboboxInput
                          id={`filter-${filter.id}`}
                          placeholder={filter.placeholder ?? "Select…"}
                          showTrigger
                          className="text-xs"
                        />
                        <ComboboxContent>
                          <ComboboxEmpty>No options</ComboboxEmpty>
                          <ComboboxList>
                            {(filter.options ?? []).map((option) => (
                              <ComboboxItem
                                key={option.value}
                                value={option.value}
                                disabled={option.disabled}
                              >
                                {option.label}
                              </ComboboxItem>
                            ))}
                          </ComboboxList>
                        </ComboboxContent>
                      </Combobox>
                    ) : filter.type === "menu" ? (
                      <DataTableFilterMenu
                        filter={filter}
                        value={value}
                        onChange={(next) =>
                          handleFilterChange(filter.id, next)
                        }
                      />
                    ) : (
                      <Combobox
                        value={current}
                        onValueChange={(next) =>
                          handleFilterChange(filter.id, next ?? "")
                        }
                      >
                        <ComboboxTrigger>
                          <ComboboxValue>
                            {current || filter.placeholder}
                          </ComboboxValue>
                        </ComboboxTrigger>
                        <ComboboxContent>
                          <ComboboxEmpty>No options</ComboboxEmpty>
                          <ComboboxList>
                            <ComboboxItem value="">All</ComboboxItem>
                            {(filter.options ?? []).map((option) => (
                              <ComboboxItem
                                key={option.value}
                                value={option.value}
                                disabled={option.disabled}
                              >
                                {option.label}
                              </ComboboxItem>
                            ))}
                          </ComboboxList>
                        </ComboboxContent>
                      </Combobox>
                    )}
                  </div>
                );
              })}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
