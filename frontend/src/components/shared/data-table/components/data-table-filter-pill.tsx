"use client";

import { X, Pencil } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { Badge } from "@/components/ui/badge";
import {
  Avatar,
  AvatarFallback,
  AvatarImage,
} from "@/components/ui/avatar";
import type { DataTableFilter, DataTableFilterCondition } from "../types";

interface FilterPillProps {
  condition: DataTableFilterCondition;
  filter: DataTableFilter;
  onRemove: () => void;
  onEdit?: () => void;
}

/**
 * Renders an active filter as a pill with vertical separators between
 * field, operator, and value segments. Clicking a segment opens the filter
 * builder in edit mode for this condition (via onEdit).
 *
 * People values (filter.people) render with an Avatar.
 * Multiple values show a Badge count when there isn't room for all labels.
 */
export function FilterPill({
  condition,
  filter,
  onRemove,
  onEdit,
}: FilterPillProps) {
  const isMulti = filter.type === "multi-select";
  const isPeople = filter.people;
  const optionByValue = new Map(
    filter.options.map((o) => [o.value, o]),
  );

  const valueLabels = condition.values
    .map((v) => optionByValue.get(v)?.label || v)
    .filter(Boolean);

  const handleEdit = () => {
    onEdit?.();
  };

  return (
    <span
      className="inline-flex items-center gap-1 rounded-md border border-input bg-muted px-2 py-1 text-xs"
    >
      {/* Field segment — clickable to edit */}
      <Button
        variant="ghost"
        size="sm"
        className="px-1.5 text-foreground font-medium"
        onClick={handleEdit}
        aria-label={`Edit ${filter.label} field`}
      >
        {filter.label}
      </Button>

      <Separator orientation="vertical" className="mx-1" />

      {/* Operator segment — clickable to edit */}
      <Button
        variant="ghost"
        size="sm"
        className="px-1.5 text-muted-foreground"
        onClick={handleEdit}
        aria-label={`Edit operator`}
      >
        {condition.operator}
      </Button>

      <Separator orientation="vertical" className="mx-1" />

      {/* Value segment */}
      <span className="flex items-center gap-1">
        {isPeople && condition.values.length > 0 ? (
          <>
            {condition.values.slice(0, 2).map((v) => {
              const opt = optionByValue.get(v);
              return (
                <Avatar key={v} size="sm" className="mr-1">
                  {opt?.avatarUrl ? (
                    <AvatarImage src={opt.avatarUrl} />
                  ) : (
                    <AvatarFallback>
                      {opt?.label?.charAt(0) || v.charAt(0)}
                    </AvatarFallback>
                  )}
                </Avatar>
              );
            })}
            {condition.values.length > 2 && (
              <Badge variant="outline">
                +{condition.values.length - 2}
              </Badge>
            )}
          </>
        ) : isMulti && condition.values.length > 3 ? (
          <Badge variant="outline">{condition.values.length} selected</Badge>
        ) : (
          valueLabels.map((label) => (
            <span key={label} className="truncate max-w-[120px]">
              {label}
            </span>
          ))
        )}
      </span>

      <Button
        variant="outline"
        size="sm"
        className="p-1 ml-1"
        onClick={onRemove}
        aria-label="Remove filter"
      >
        <X className="size-3.5" />
      </Button>

      {onEdit && (
        <Button
          variant="outline"
          size="sm"
          className="p-1 ml-1"
          onClick={handleEdit}
          aria-label="Edit filter"
        >
          <Pencil className="size-3.5" />
        </Button>
      )}
    </span>
  );
}
