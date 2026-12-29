import { listSchools } from "./schools.api";
import { schoolKeys } from "./schools.keys";

/**
 * schoolOptions returns the canonical TanStack Query options for school queries.
 */
export function schoolOptions() {
  return {
    list: () => ({
      queryKey: schoolKeys.list(),
      queryFn: listSchools,
      staleTime: 5 * 60 * 1000,
    }),
  };
}
