"use client";

import { useCallback, useMemo } from "react";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Button } from "@/components/ui/button";
import { ChevronRight, Check } from "lucide-react";
import type { DataTableFilter, DataTableFilterMenuNode } from "../types";

interface DataTableFilterMenuProps {
  filter: DataTableFilter;
  value: unknown;
  onChange: (value: unknown) => void;
}

export function DataTableFilterMenu({
  filter,
  value,
  onChange,
}: DataTableFilterMenuProps) {
  const isMulti = filter.type === "multi-select";
  const currentValue = useMemo(() => {
    if (isMulti) {
      return Array.isArray(value) ? value : [];
    }
    return typeof value === "string" ? value : "";
  }, [value, isMulti]);

  const isSelected = useCallback(
    (val: string) => {
      if (isMulti) {
        return Array.isArray(currentValue) && currentValue.includes(val);
      }
      return currentValue === val;
    },
    [currentValue, isMulti],
  );

  const handleSelect = useCallback(
    (val: string) => {
      if (isMulti) {
        const arr = Array.isArray(currentValue) ? currentValue : [];
        onChange(
          arr.includes(val) ? arr.filter((v) => v !== val) : [...arr, val],
        );
      } else {
        onChange(currentValue === val ? "" : val);
      }
    },
    [currentValue, isMulti, onChange],
  );

  const renderNodes = (nodes: DataTableFilterMenuNode[]) => (
    <>
      {nodes.map((node, index) => {
        if (node.type === "item") {
          return (
            <DropdownMenuItem
              key={node.value}
              disabled={node.disabled}
              onSelect={() => handleSelect(node.value)}
              className={isSelected(node.value)
                ? "bg-accent text-accent-foreground"
                : undefined}
            >
              {isSelected(node.value) && (
                <Check className="mr-2 h-3.5 w-3.5" />
              )}
              {node.label}
            </DropdownMenuItem>
          );
        }

        if (node.type === "group") {
          return (
            <DropdownMenuGroup key={node.label}>
              <DropdownMenuLabel>{node.label}</DropdownMenuLabel>
              {renderNodes(node.items)}
              {index < nodes.length - 1 && <DropdownMenuSeparator />}
            </DropdownMenuGroup>
          );
        }

        if (node.type === "submenu") {
          return (
            <DropdownMenuSub key={node.label}>
              <DropdownMenuSubTrigger>
                {node.label}
                <ChevronRight className="ml-auto size-3.5" />
              </DropdownMenuSubTrigger>
              <DropdownMenuSubContent>
                {renderNodes(node.items)}
              </DropdownMenuSubContent>
            </DropdownMenuSub>
          );
        }

        return null;
      })}
    </>
  );

  const label = isMulti
    ? currentValue.length === 0
      ? (filter.placeholder ?? "Select…")
      : `${currentValue.length} selected`
    : currentValue || (filter.placeholder ?? "Select…");

  return (
    <DropdownMenu>
      <DropdownMenuTrigger>
        <Button
          variant="outline"
          size="sm"
          className="w-full text-xs justify-between"
        >
          {label}
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        {renderNodes(filter.menu ?? [])}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
