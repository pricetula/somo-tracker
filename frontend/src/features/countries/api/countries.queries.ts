import { listCountries } from "./countries.api";
import { countryKeys } from "./countries.keys";

/**
 * countryOptions returns the canonical TanStack Query options for the
 * countries list query. Centralises queryKey, queryFn and staleTime so
 * callers and invalidateQueries reference the same shape.
 */
export function countryOptions() {
  return {
    queryKey: countryKeys.list(),
    queryFn: listCountries,
    staleTime: 5 * 60 * 1000,
  } as const;
}
