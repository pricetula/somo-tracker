"use client";

import * as React from "react";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuGroup,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Button } from "@/components/ui/button";
import { Plus } from "lucide-react";
import { cn } from "@/lib/utils";
import type { DataTableFilter } from "../types";

interface DataTableAddFilterDropdownProps {
  availableFilters: DataTableFilter[];
  onAddFilter: (filterId: string) => void;
}

/**
 * Compact Plus icon button that opens a dropdown of available (not yet active)
 * filters. Supports grouping via the filter's `group` property.
 * Selecting a filter invokes onAddFilter with the filter's id.
 */
export function DataTableAddFilterDropdown({
  availableFilters,
  onAddFilter,
}: DataTableAddFilterDropdownProps) {
  const hasGroups = availableFilters.some((f) => f.group);

  // Group filters by their group property, preserving order.
  const { groups, ungrouped } = React.useMemo(() => {
    const groupsMap = new Map<string, DataTableFilter[]>();
    const ungroupedList: DataTableFilter[] = [];
    for (const filter of availableFilters) {
      if (filter.group) {
        if (!groupsMap.has(filter.group)) {
          groupsMap.set(filter.group, []);
        }
        groupsMap.get(filter.group)!.push(filter);
      } else {
        ungroupedList.push(filter);
      }
    }
    return { groups: groupsMap, ungrouped: ungroupedList };
  }, [availableFilters]);

  const groupEntries = Array.from(groups.entries());

  return (
    <DropdownMenu>
      <DropdownMenuTrigger>
        <Button
          variant="outline"
          size="xs"
          className="shrink-0 p-1.5"
          aria-label="Add filter"
        >
          <Plus className="size-4" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start">
        <div className="p-2">
          <div className="text-xs font-medium mb-2">Add filter</div>
          {hasGroups ? (
            <>
              {ungrouped.length > 0 && (
                <>
                  <DropdownMenuGroup>
                    <DropdownMenuLabel>Filters</DropdownMenuLabel>
                    {ungrouped.map((filter) => (
                      <DropdownMenuItem
                        key={filter.id}
                        onSelect={() => onAddFilter(filter.id)}
                        className="text-xs"
                      >
                        {filter.label}
                      </DropdownMenuItem>
                    ))}
                  </DropdownMenuGroup>
                  {groupEntries.length > 0 && <DropdownMenuSeparator />}
                </>
              )}
              {groupEntries.map(([groupName, filters], index) => (
                <DropdownMenuGroup key={groupName}>
                  <DropdownMenuLabel>{groupName}</DropdownMenuLabel>
                  {filters.map((filter) => (
                    <DropdownMenuItem
                      key={filter.id}
                      onSelect={() => onAddFilter(filter.id)}
                      className="text-xs"
                    >
                      {filter.label}
                    </DropdownMenuItem>
                  ))}
                </DropdownMenuGroup>
              ))}
            </>
          ) : (
            <>
              {ungrouped.map((filter) => (
                <DropdownMenuItem
                  key={filter.id}
                  onSelect={() => onAddFilter(filter.id)}
                  className="text-xs"
                >
                  {filter.label}
                </DropdownMenuItem>
              ))}
              {ungrouped.length === 0 && (
                <div className="text-xs text-muted-foreground">
                  All filters are active.
                </div>
              )}
            </>
          )}
        </div>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
