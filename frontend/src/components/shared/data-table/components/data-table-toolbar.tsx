"use client";

import Link from "next/link";
import { cn } from "@/lib/utils";
import { Button, buttonVariants } from "@/components/ui/button";
import { FilterDropdown } from "./filter-dropdown";
import { Input } from "@/components/ui/input";
import { Plus } from "lucide-react";
import type { FilterGroup } from "../types";

interface DataTableToolbarProps {
  /**
   * Optional URL for an "Add" action. When provided, a link button (+) is
   * rendered that navigates to this URL on click.
   */
  addUrl?: string;

  /**
   * Current search value.
   */
  search?: string;

  /**
   * Callback invoked when search value changes.
   */
  onSearchChange?: (next: string) => void;

  /**
   * Optional filter groups rendered in a dropdown next to the search input.
   */
  filterGroups?: FilterGroup[];

  /**
   * Current filter values, keyed by filter group key.
   */
  filters?: Record<string, string | string[]>;

  /**
   * Callback invoked when filter selections change.
   */
  onFiltersChange?: (
    next: Record<string, string | string[]>,
  ) => void;
}

export function DataTableToolbar({
  addUrl,
  search,
  onSearchChange,
  filterGroups,
  filters,
  onFiltersChange,
}: DataTableToolbarProps) {
  return (
    <div className="flex items-center justify-between gap-3 border-b border-background pb-2">
      <div className="flex items-center gap-2 min-w-0">
        <Input
          placeholder="Search…"
          value={search ?? ""}
          onChange={(e) => onSearchChange?.(e.target.value)}
          className="w-full min-w-[200px] shrink-0"
        />
        {filterGroups && filterGroups.length > 0 && (
          <FilterDropdown
            groups={filterGroups}
            filters={filters ?? {}}
            onFiltersChange={onFiltersChange}
          />
        )}
      </div>
      <div className="flex items-center gap-2 shrink-0">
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
