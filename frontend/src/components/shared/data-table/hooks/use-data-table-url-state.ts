"use client";

import { useCallback, useMemo } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import type { SortingState } from "@tanstack/react-table";

interface UrlState {
  sorting: SortingState;
}

export function readFromUrl(
  searchParams: URLSearchParams,
  initialSorting: SortingState,
): UrlState {
  const sort = searchParams.get("sort");
  const order = searchParams.get("order");
  const sorting: SortingState = sort
    ? [{ id: sort, desc: order === "desc" }]
    : initialSorting;

  return { sorting };
}

export function useDataTableUrlState(
  initialSorting: SortingState = [],
) {
  const searchParams = useSearchParams();
  const router = useRouter();
  const pathname = usePathname();

  // State is derived from the URL on every render, so browser back/forward
  // navigation restores table state without any effect-driven setState.
  const state = useMemo(
    () => readFromUrl(searchParams, initialSorting),
    [searchParams, initialSorting],
  );

  const commit = useCallback(
    (next: UrlState, method: "push" | "replace" = "push") => {
      const params = new URLSearchParams(searchParams);

      params.delete("sort");
      params.delete("order");

      if (next.sorting.length) {
        params.set("sort", next.sorting[0].id);
        params.set("order", next.sorting[0].desc ? "desc" : "asc");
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

  return {
    sorting: state.sorting,
    setSorting,
  };
}
