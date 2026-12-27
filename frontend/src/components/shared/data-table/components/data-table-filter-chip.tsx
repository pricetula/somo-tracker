"use client";

import * as React from "react";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Button } from "@/components/ui/button";
import { X, Check, ChevronDown } from "lucide-react";
import { cn } from "@/lib/utils";
import type { DataTableFilter } from "../types";

interface DataTableFilterChipProps {
  filter: DataTableFilter;
  value: unknown;
  onChange: (value: unknown) => void;
  onRemove: () => void;
}

/**
 * Resolve the human-readable label(s) for a filter's current value.
 * For select: returns the matching option's label, or the raw value.
 * For multi-select: returns a concise summary ("N selected") or comma-joined labels.
 */
function resolveValueLabel(
  filter: DataTableFilter,
  value: unknown,
): string {
  const options = filter.options ?? [];
  const optionByValue = new Map(
    options.map((o) => [String(o.value), o.label]),
  );

  if (filter.type === "multi-select") {
    const values = Array.isArray(value) ? value : [];
    if (values.length === 0) return "";
    if (values.length === 1) {
      return optionByValue.get(String(values[0])) ?? String(values[0]);
    }
    return `${values.length} selected`;
  }

  // select
  if (typeof value === "string" && value.length > 0) {
    return optionByValue.get(value) ?? value;
  }
  return "";
}

export function DataTableFilterChip({
  filter,
  value,
  onChange,
  onRemove,
}: DataTableFilterChipProps) {
  const isMulti = filter.type === "multi-select";
  const currentValues: string[] = isMulti
    ? (Array.isArray(value) ? (value as string[]) : [])
    : [];
  const currentValue: string = isMulti
    ? ""
    : (typeof value === "string" ? value : "");

  const isSelected = (optionValue: string) => {
    if (isMulti) {
      return currentValues.includes(optionValue);
    }
    return currentValue === optionValue;
  };

  const handleSelect = (optionValue: string) => {
    if (isMulti) {
      const next = isSelected(optionValue)
        ? currentValues.filter((v) => v !== optionValue)
        : [...currentValues, optionValue];
      onChange(next);
    } else {
      onChange(currentValue === optionValue ? "" : optionValue);
    }
  };

  const valueLabel = resolveValueLabel(filter, value);
  const hasValue = isMulti ? currentValues.length > 0 : currentValue.length > 0;

  return (
    <DropdownMenu>
      <DropdownMenuTrigger>
        <Button
          variant="outline"
          size="xs"
          className={cn(
            "flex items-center gap-1.5 px-2 py-1.5 text-xs border border-input bg-background hover:bg-muted transition-colors",
          )}
        >
          <span className="font-medium">{filter.label}</span>{" "}
          {valueLabel ? (
            <span
              className={cn(
                "text-xs text-muted-foreground truncate",
                hasValue ? "font-medium text-foreground" : "",
              )}
              title={valueLabel || undefined}
            >
              {valueLabel}
            </span>
          ) : (
            <span className="text-xs text-muted-foreground truncate">—</span>
          )}
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              onRemove();
            }}
            aria-label={`Remove ${filter.label} filter`}
            className={cn(
              "-mr-1 ml-1.5 p-0 text-xs text-muted-foreground hover:text-foreground hover:bg-muted rounded",
            )}
          >
            <X className="size-3.5" />
          </button>
          <ChevronDown
            className="ml-auto size-3.5 text-muted-foreground pointer-events-none"
          />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start">
        {filter.type === "multi-select" ? (
          <div className="p-2">
            <div className="text-xs font-medium mb-2">{filter.label}</div>
            {(filter.options ?? []).map((option) => (
              <DropdownMenuItem
                key={option.value}
                disabled={option.disabled}
                onSelect={() => handleSelect(option.value)}
                className={cn(
                  "flex items-center gap-2 text-xs",
                  isSelected(option.value)
                    ? "bg-accent text-accent-foreground"
                    : "text-muted-foreground hover:text-foreground hover:bg-muted/50",
                )}
              >
                <span className="w-3.5 h-3.5 rounded border flex items-center justify-center shrink-0">
                  {isSelected(option.value) && (
                    <Check className="size-2.5" />
                  )}
                </span>
                {option.label}
              </DropdownMenuItem>
            ))}
            {filter.options && filter.options.length > 0 && (
              <DropdownMenuSeparator />
            )}
            <DropdownMenuItem
              onSelect={() => onChange([])}
              className="text-xs text-destructive hover:bg-destructive/10"
            >
              Clear all
            </DropdownMenuItem>
          </div>
        ) : (
          <div className="p-2">
            <div className="text-xs font-medium mb-2">{filter.label}</div>
            <DropdownMenuItem
              onSelect={() => onChange("")}
              className={cn(
                "text-xs",
                !currentValues
                  ? "bg-accent text-accent-foreground"
                  : "text-muted-foreground hover:text-foreground hover:bg-muted/50",
              )}
            >
              {currentValues ? (
                <>
                  <Check className="mr-2 size-3.5" />
                  All
                </>
              ) : (
                "All"
              )}
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            {(filter.options ?? []).map((option) => (
              <DropdownMenuItem
                key={option.value}
                disabled={option.disabled}
                onSelect={() => handleSelect(option.value)}
                className={cn(
                  "flex items-center gap-2 text-xs",
                  isSelected(option.value)
                    ? "bg-accent text-accent-foreground"
                    : "text-muted-foreground hover:text-foreground hover:bg-muted/50",
                )}
              >
                {isSelected(option.value) && (
                  <Check className="mr-2 size-3.5" />
                )}
                {option.label}
              </DropdownMenuItem>
            ))}
          </div>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
