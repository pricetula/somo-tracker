"use client";

import * as React from "react";
import { cn } from "@/lib/utils";
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Filter } from "lucide-react";

import type { FilterGroup } from "../types";

interface FilterDropdownProps {
  groups: FilterGroup[];
  filters: Record<string, string | string[]>;
  onFiltersChange?: (next: Record<string, string | string[]>) => void;
}

export function FilterDropdown({
  groups,
  filters,
  onFiltersChange,
}: FilterDropdownProps) {
  const handleFiltersChange = onFiltersChange ?? (() => {});

  const activeCount = React.useMemo(() => {
    let count = 0;
    for (const group of groups) {
      const value = filters[group.key];
      if (value) {
        count += Array.isArray(value) ? value.length : 1;
      }
    }
    return count;
  }, [groups, filters]);

  const handleOptionSelect = (
    groupKey: string,
    optionKey: string,
    checked: boolean,
    multi: boolean,
  ) => {
    const current = filters[groupKey];
    const currentValues = Array.isArray(current)
      ? [...current]
      : current
        ? [current]
        : [];

    let nextValues: string[];
    if (multi) {
      if (checked) {
        nextValues = [...currentValues, optionKey];
      } else {
        nextValues = currentValues.filter((v) => v !== optionKey);
      }
    } else {
      nextValues = checked ? [optionKey] : [];
    }

    const next: Record<string, string | string[]> = { ...filters };
    if (nextValues.length > 0) {
      next[groupKey] = nextValues;
    } else {
      delete next[groupKey];
    }
    handleFiltersChange(next);
  };

  const isOptionSelected = (groupKey: string, optionKey: string): boolean => {
    const value = filters[groupKey];
    if (!value) return false;
    const values = Array.isArray(value) ? value : [value];
    return values.includes(optionKey);
  };

  return (
    <DropdownMenu>
      <DropdownMenuTrigger className="shrink-0" aria-label="Filters">
        <span
          className={cn(
            "inline-flex items-center gap-1.5 rounded-md border border-input bg-transparent px-2.5 py-1 text-xs font-medium transition-colors hover:bg-accent hover:text-accent-foreground focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none disabled:opacity-50",
            activeCount > 0 && "bg-accent text-accent-foreground",
          )}
        >
          <Filter className="size-3.5" />
          <span className="ml-1">Filter</span>
          {activeCount > 0 && <span className="ml-1 badge">{activeCount}</span>}
        </span>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start">
        {groups.map((group) => {
          const multi = group.multi ?? false;

          return (
            <DropdownMenuSub key={group.key}>
              <DropdownMenuSubTrigger className="justify-between px-2 py-1.5 text-xs font-medium">
                {group.icon && <span className="mr-1">{group.icon}</span>}
                {group.label}
              </DropdownMenuSubTrigger>
              <DropdownMenuSubContent>
                {group.options.map((option) => {
                  if (option.items) {
                    return (
                      <DropdownMenuSub key={option.key}>
                        <DropdownMenuSubTrigger className="justify-between pl-7.5 py-1 text-xs">
                          {option.icon && (
                            <span className="mr-1">{option.icon}</span>
                          )}
                          {option.label}
                        </DropdownMenuSubTrigger>
                        <DropdownMenuSubContent>
                          {option.items.map((subOption) => (
                            <DropdownMenuCheckboxItem
                              key={subOption.key}
                              checked={isOptionSelected(
                                group.key,
                                subOption.key,
                              )}
                              onCheckedChange={(checked) =>
                                handleOptionSelect(
                                  group.key,
                                  subOption.key,
                                  checked,
                                  multi,
                                )
                              }
                            >
                              {subOption.icon && (
                                <span className="mr-2">{subOption.icon}</span>
                              )}
                              {subOption.label}
                            </DropdownMenuCheckboxItem>
                          ))}
                        </DropdownMenuSubContent>
                      </DropdownMenuSub>
                    );
                  }
                  return (
                    <DropdownMenuCheckboxItem
                      key={option.key}
                      checked={isOptionSelected(group.key, option.key)}
                      onCheckedChange={(checked) =>
                        handleOptionSelect(
                          group.key,
                          option.key,
                          checked,
                          multi,
                        )
                      }
                    >
                      {option.icon && (
                        <span className="mr-2">{option.icon}</span>
                      )}
                      {option.label}
                    </DropdownMenuCheckboxItem>
                  );
                })}
              </DropdownMenuSubContent>
            </DropdownMenuSub>
          );
        })}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
