"use client";

import { useCallback, useMemo } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import type { SortingState } from "@tanstack/react-table";
import type { DataTableFilter, DataTableFilterCondition } from "../types";

interface UrlState {
  search: string;
  sorting: SortingState;
  filterConditions: DataTableFilterCondition[];
}

const OP_SUFFIX = "__op";

function readFilterConditionsFromUrl(
  searchParams: URLSearchParams,
  filterDefs: DataTableFilter[] = [],
): DataTableFilterCondition[] {
  const filterById = new Map(filterDefs.map((f) => [f.id, f]));
  const conditionsMap = new Map<string, DataTableFilterCondition>();

  for (const [key, value] of searchParams.entries()) {
    if (key === "search" || key === "sort" || key === "order") {
      continue;
    }

    // Detect operator key: fieldId__op
    if (key.endsWith(OP_SUFFIX)) {
      const fieldId = key.slice(0, -OP_SUFFIX.length);
      let cond = conditionsMap.get(fieldId);
      if (!cond) {
        cond = { fieldId, operator: filterById.get(fieldId)?.operators?.[0] ?? "is", values: [] };
        conditionsMap.set(fieldId, cond);
      }
      cond.operator = value;
      continue;
    }

    // Regular value key
    const filterDef = filterById.get(key);
    if (!filterDef) continue;

    let cond = conditionsMap.get(key);
    if (!cond) {
      cond = {
        fieldId: key,
        operator: filterDef.operators?.[0] ?? "is",
        values: [],
      };
      conditionsMap.set(key, cond);
    }
    if (value) {
      cond.values.push(value);
    }
  }

  return Array.from(conditionsMap.values());
}

export function readFromUrl(
  searchParams: URLSearchParams,
  initialSorting: SortingState,
  filterDefs: DataTableFilter[] = [],
): UrlState {
  const search = searchParams.get("search") ?? "";

  const sort = searchParams.get("sort");
  const order = searchParams.get("order");
  const sorting: SortingState = sort
    ? [{ id: sort, desc: order === "desc" }]
    : initialSorting;

  const filterConditions = readFilterConditionsFromUrl(searchParams, filterDefs);

  return { search, sorting, filterConditions };
}

export function useDataTableUrlState(
  initialFilterConditions: DataTableFilterCondition[] = [],
  initialSorting: SortingState = [],
  filterDefs: DataTableFilter[] = [],
) {
  const searchParams = useSearchParams();
  const router = useRouter();
  const pathname = usePathname();

  // State is derived from the URL on every render, so browser back/forward
  // navigation restores table state without any effect-driven setState.
  const state = useMemo(
    () => readFromUrl(searchParams, initialSorting, filterDefs),
    [searchParams, initialSorting, filterDefs],
  );

  // Merge initial conditions on top of URL state (URL wins for present keys).
  const filterConditions = useMemo(() => {
    const byField = new Map(state.filterConditions.map((c) => [c.fieldId, c]));
    for (const initial of initialFilterConditions) {
      if (!byField.has(initial.fieldId)) {
        byField.set(initial.fieldId, initial);
      }
    }
    return Array.from(byField.values());
  }, [state.filterConditions, initialFilterConditions]);

  const commit = useCallback(
    (next: UrlState, method: "push" | "replace" = "push") => {
      const params = new URLSearchParams(searchParams);

      params.delete("search");
      params.delete("sort");
      params.delete("order");

      // Remove all existing filter condition keys.
      const seenFieldIds = new Set<string>();
      for (const [key] of searchParams.entries()) {
        if (key === "search" || key === "sort" || key === "order") continue;
        const fieldId = key.endsWith(OP_SUFFIX) ? key.slice(0, -OP_SUFFIX.length) : key;
        if (filterDefs.some((f) => f.id === fieldId)) {
          seenFieldIds.add(fieldId);
          params.delete(key);
        }
      }

      if (next.search) {
        params.set("search", next.search);
      }

      if (next.sorting.length) {
        params.set("sort", next.sorting[0].id);
        params.set("order", next.sorting[0].desc ? "desc" : "asc");
      }

      for (const condition of next.filterConditions) {
        if (condition.values.length === 0) continue;
        for (const value of condition.values) {
          params.append(condition.fieldId, String(value));
        }
        if (condition.operator) {
          params.set(`${condition.fieldId}${OP_SUFFIX}`, condition.operator);
        }
      }

      const url = params.toString()
        ? `${pathname}?${params.toString()}`
        : pathname;
      const options = { scroll: false };
      if (method === "replace") {
        router.replace(url, options);
      } else {
        router.push(url, options);
      }
    },
    [pathname, router, filterDefs, searchParams],
  );

  const setSearch = useCallback(
    (value: string) => {
      commit({ ...state, search: value }, "replace");
    },
    [state, commit],
  );

  const setSorting = useCallback(
    (next: SortingState) => {
      commit({ ...state, sorting: next });
    },
    [state, commit],
  );

  const setFilterConditions = useCallback(
    (next: DataTableFilterCondition[]) => {
      commit({ ...state, filterConditions: next });
    },
    [state, commit],
  );

  return {
    search: state.search,
    sorting: state.sorting,
    filterConditions,
    setSearch,
    setSorting,
    setFilterConditions,
  };
}
