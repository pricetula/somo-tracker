"use client";

import { useCallback, useState } from "react";
import { Plus } from "lucide-react";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { Checkbox } from "@/components/ui/checkbox";
import type { DataTableFilter, DataTableFilterCondition } from "../types";

interface DataTableFilterBuilderProps {
  filters: DataTableFilter[];
  conditions: DataTableFilterCondition[];
  onChange: (conditions: DataTableFilterCondition[]) => void;
}

/**
 * Filter builder rendered inside a DropdownMenu.
 *
 * Each filter field is a DropdownMenuSub. Hovering opens a submenu with:
 *   1. Operator DropdownMenuRadioGroup (is / is not / includes / …)
 *   2. Separator
 *   3. Value CheckboxItems (multi-select) or DropdownMenuItems (single select)
 *
 * Selecting values appends/replaces a FilterCondition in the conditions array.
 */
export function DataTableFilterBuilder({
  filters,
  conditions,
  onChange,
}: DataTableFilterBuilderProps) {
  const [draft, setDraft] = useState<DataTableFilterCondition | null>(null);

  const startDraft = useCallback(
    (fieldId: string) => {
      const filter = filters.find((f) => f.id === fieldId);
      const existing = conditions.find((c) => c.fieldId === fieldId);
      setDraft({
        fieldId,
        operator: existing?.operator ?? filter?.operators?.[0] ?? "is",
        values: existing?.values ?? [],
      });
    },
    [conditions, filters],
  );

  const setOperator = useCallback(
    (operator: string) => {
      setDraft((d: DataTableFilterCondition | null) =>
        d ? { ...d, operator } : null,
      );
    },
    [],
  );

  const toggleValue = useCallback(
    (value: string) => {
      setDraft((d: DataTableFilterCondition | null) => {
        if (!d) return null;
        const includes = d.values.includes(value);
        return includes
          ? { ...d, values: d.values.filter((v) => v !== value) }
          : { ...d, values: [...d.values, value] };
      });
    },
    [],
  );

  const setSingleValue = useCallback(
    (value: string) => {
      setDraft((d: DataTableFilterCondition | null) =>
        d ? { ...d, values: [value] } : null,
      );
    },
    [],
  );

  const applyDraft = useCallback(() => {
    if (!draft) return;
    const next = conditions.filter((c) => c.fieldId !== draft.fieldId);
    if (draft.values.length > 0) {
      next.push(draft);
    }
    onChange(next);
    setDraft(null);
  }, [draft, conditions, onChange]);

  const clearDraft = useCallback(() => {
    setDraft(null);
  }, []);

  return (
    <DropdownMenu>
      <DropdownMenuTrigger>
        <Button variant="outline" size="sm">
          <Plus className="mr-1 size-3.5" /> Add filter
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" className="w-80">
        <div className="p-2">
          <div className="text-xs font-medium mb-2">Add filter</div>
          {filters.map((filter) => {
            const isMulti = filter.type === "multi-select";
            const operators = filter.operators ?? ["is"];
            const existingCondition = conditions.find(
              (c) => c.fieldId === filter.id,
            );
            const isEditing = draft?.fieldId === filter.id;

            return (
              <DropdownMenuSub key={filter.id}>
                <DropdownMenuSubTrigger className="flex justify-between px-2 py-1.5 text-sm">
                  {filter.label}
                  {existingCondition && (
                    <span className="text-[10px] text-muted-foreground">
                      {existingCondition.values.length} selected
                    </span>
                  )}
                </DropdownMenuSubTrigger>
                <DropdownMenuSubContent className="p-2 w-64">
                  {/* Operator DropdownMenuRadioGroup */}
                  {operators.length > 1 && (
                    <>
                      <div className="text-xs font-semibold mb-1">Operator</div>
                      <DropdownMenuRadioGroup
                        value={
                          isEditing
                            ? draft?.operator
                            : existingCondition?.operator ?? operators[0]
                        }
                        onValueChange={(value: string) => {
                          setOperator(value);
                        }}
                      >
                        {operators.map((op) => (
                          <DropdownMenuRadioItem
                            key={op}
                            value={op}
                            className="text-xs"
                          >
                            {op}
                          </DropdownMenuRadioItem>
                        ))}
                      </DropdownMenuRadioGroup>
                      <Separator className="my-1.5" />
                    </>
                  )}

                  {/* Values */}
                  <div className="text-xs font-semibold mb-1">
                    {isMulti ? "Values" : "Value"}
                  </div>
                  <div className="max-h-48 overflow-y-auto">
                    {isMulti ? (
                      filter.options.map((option) => (
                        <Checkbox
                          key={option.value}
                          checked={
                            isEditing
                              ? draft?.values.includes(option.value)
                              : existingCondition?.values.includes(
                                  option.value,
                                )
                          }
                          onCheckedChange={(checked: boolean) => {
                            if (checked) toggleValue(option.value);
                            else toggleValue(option.value);
                          }}
                          className="flex items-center gap-2"
                        >
                          <span className="text-xs">{option.label}</span>
                        </Checkbox>
                      ))
                    ) : (
                      filter.options.map((option) => (
                        <DropdownMenuItem
                          key={option.value}
                          disabled={option.disabled}
                          onSelect={() => setSingleValue(option.value)}
                          className={
                            isEditing
                              ? draft?.values[0] === option.value
                                ? "bg-accent text-accent-foreground"
                                : undefined
                              : existingCondition?.values[0] === option.value
                                ? "bg-accent text-accent-foreground"
                                : undefined
                          }
                        >
                          {option.label}
                        </DropdownMenuItem>
                      ))
                    )}
                  </div>

                  {isEditing && (
                    <Separator className="my-1.5" />
                  )}
                  {isEditing && (
                    <div className="flex gap-2">
                      <Button
                        variant="outline"
                        size="xs"
                        onClick={clearDraft}
                        className="flex-1"
                      >
                        Cancel
                      </Button>
                      <Button
                        variant="default"
                        size="xs"
                        onClick={applyDraft}
                        disabled={draft?.values.length === 0}
                        className="flex-1"
                      >
                        Apply
                      </Button>
                    </div>
                  )}
                </DropdownMenuSubContent>
              </DropdownMenuSub>
            );
          })}
        </div>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
