"use client";

import { useCallback, useMemo } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import type { SortingState } from "@tanstack/react-table";

const FILTER_PARAM_PREFIX = "f_";

interface UrlState {
  sorting: SortingState;
  filters: Record<string, string | string[]>;
  search: string;
}

function readFiltersFromUrl(
  searchParams: URLSearchParams,
): Record<string, string | string[]> {
  const filters: Record<string, string | string[]> = {};
  for (const [key, value] of searchParams.entries()) {
    if (!key.startsWith(FILTER_PARAM_PREFIX)) continue;
    const filterKey = key.slice(FILTER_PARAM_PREFIX.length);
    const existing = filters[filterKey];
    if (existing === undefined) {
      filters[filterKey] = value;
    } else if (Array.isArray(existing)) {
      existing.push(value);
    } else {
      filters[filterKey] = [existing, value];
    }
  }
  return filters;
}

export function readFromUrl(
  searchParams: URLSearchParams,
  initialSorting: SortingState,
  initialFilters: Record<string, string | string[]> = {},
  initialSearch = "",
): UrlState {
  const sort = searchParams.get("sort");
  const order = searchParams.get("order");
  const sorting: SortingState = sort
    ? [{ id: sort, desc: order === "desc" }]
    : initialSorting;

  const urlFilters = readFiltersFromUrl(searchParams);
  // URL filters take precedence over initial filters when present in the URL.
  const filters = { ...initialFilters, ...urlFilters };

  const search = searchParams.get("search") ?? initialSearch;

  return { sorting, filters, search };
}

export function useDataTableUrlState(
  initialSorting: SortingState = [],
  initialFilters: Record<string, string | string[]> = {},
  initialSearch = "",
) {
  const searchParams = useSearchParams();
  const router = useRouter();
  const pathname = usePathname();

  // State is derived from the URL on every render, so browser back/forward
  // navigation restores table state without any effect-driven setState.
  const state = useMemo(
    () =>
      readFromUrl(searchParams, initialSorting, initialFilters, initialSearch),
    [searchParams, initialSorting, initialFilters, initialSearch],
  );

  const commit = useCallback(
    (next: UrlState, method: "push" | "replace" = "push") => {
      const params = new URLSearchParams(searchParams);

      params.delete("sort");
      params.delete("order");
      params.delete("search");

      // Remove existing filter params so we write the full set fresh.
      for (const key of params.keys()) {
        if (key.startsWith(FILTER_PARAM_PREFIX)) {
          params.delete(key);
        }
      }

      if (next.sorting.length) {
        params.set("sort", next.sorting[0].id);
        params.set("order", next.sorting[0].desc ? "desc" : "asc");
      }

      if (next.search) {
        params.set("search", next.search);
      }

      for (const [key, value] of Object.entries(next.filters)) {
        if (!value) continue;
        const values = Array.isArray(value) ? value : [value];
        for (const v of values) {
          if (v) params.append(`${FILTER_PARAM_PREFIX}${key}`, String(v));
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
    [pathname, router, searchParams],
  );

  const setSorting = useCallback(
    (next: SortingState) => {
      commit({ ...state, sorting: next });
    },
    [state, commit],
  );

  const setFilters = useCallback(
    (next: Record<string, string | string[]>) => {
      commit({ ...state, filters: next });
    },
    [state, commit],
  );

  const setSearch = useCallback(
    (next: string) => {
      commit({ ...state, search: next });
    },
    [state, commit],
  );

  return {
    sorting: state.sorting,
    filters: state.filters,
    search: state.search,
    setSorting,
    setFilters,
    setSearch,
  };
}
