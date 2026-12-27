"use client";

import { useCallback, useMemo } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import type { SortingState } from "@tanstack/react-table";
import type { DataTableFilter } from "../types";

interface UrlState {
  search: string;
  sorting: SortingState;
  filters: Record<string, unknown>;
}

export function readFromUrl(
  searchParams: URLSearchParams,
  initialFilters: Record<string, unknown>,
  initialSorting: SortingState,
  filterDefs: DataTableFilter[] = [],
): UrlState {
  const search = searchParams.get("search") ?? "";

  const sort = searchParams.get("sort");
  const order = searchParams.get("order");
  const sorting: SortingState = sort
    ? [{ id: sort, desc: order === "desc" }]
    : initialSorting;

  // Build a lookup of filter id → type so multi-select values are always
  // parsed as arrays, even when only one value is present in the URL.
  const filterTypeById = new Map(
    filterDefs.map((f) => [f.id, f.type]),
  );

  const filters: Record<string, unknown> = { ...initialFilters };
  for (const [key, value] of searchParams.entries()) {
    if (
      key === "search" ||
      key === "sort" ||
      key === "order" ||
      !(key in initialFilters)
    ) {
      continue;
    }
    const all = searchParams.getAll(key);
    const isMulti = filterTypeById.get(key) === "multi-select";
    if (isMulti) {
      // Empty multi-select becomes [], one value becomes ["active"],
      // multiple become ["active", "inactive"].
      const nonEmpty = all.filter((v) => v.length > 0);
      filters[key] = nonEmpty.length > 0 ? nonEmpty : [];
    } else {
      filters[key] = all.length > 1 ? all : all.length === 1 ? value : "";
    }
  }

  return { search, sorting, filters };
}

export function useDataTableUrlState(
  initialFilters: Record<string, unknown>,
  initialSorting: SortingState = [],
  filterDefs: DataTableFilter[] = [],
) {
  const searchParams = useSearchParams();
  const router = useRouter();
  const pathname = usePathname();

  // State is derived from the URL on every render, so browser back/forward
  // navigation restores table state without any effect-driven setState.
  const state = useMemo(
    () => readFromUrl(searchParams, initialFilters, initialSorting, filterDefs),
    [searchParams, initialFilters, initialSorting, filterDefs],
  );

  const commit = useCallback(
    (next: UrlState, method: "push" | "replace" = "push") => {
      // Start from the current URL so unrelated query parameters are
      // preserved, then overlay the table state.
      const params = new URLSearchParams(searchParams);

      // Remove table-related params before setting new values.
      params.delete("search");
      params.delete("sort");
      params.delete("order");
      for (const key of Object.keys(initialFilters)) {
        params.delete(key);
      }

      if (next.search) {
        params.set("search", next.search);
      }

      if (next.sorting.length) {
        params.set("sort", next.sorting[0].id);
        params.set("order", next.sorting[0].desc ? "desc" : "asc");
      }

      for (const [id, value] of Object.entries(next.filters)) {
        if (value === undefined || value === null || value === "") {
          params.delete(id);
          continue;
        }
        if (Array.isArray(value) && value.length === 0) {
          params.delete(id);
          continue;
        }
        // Replace any existing values for this key.
        params.delete(id);
        const values = Array.isArray(value) ? value : [String(value)];
        for (const v of values) {
          params.append(id, String(v));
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
    [pathname, router, initialFilters, searchParams],
  );

  const setSearch = useCallback(
    (value: string) => {
      // Transient search updates replace history to avoid excessive entries.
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

  const setFilters = useCallback(
    (next: Record<string, unknown>) => {
      commit({ ...state, filters: next });
    },
    [state, commit],
  );

  return {
    search: state.search,
    sorting: state.sorting,
    filters: state.filters,
    setSearch,
    setSorting,
    setFilters,
  };
}
