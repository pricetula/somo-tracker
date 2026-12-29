import { useQuery } from "@tanstack/react-query";
import { countryOptions } from "../api/countries.queries";
import type { Country } from "../types/countries";

/**
 * useCountries fetches all countries via TanStack Query.
 */
export function useCountries() {
  return useQuery<Country[], Error>(countryOptions());
}
