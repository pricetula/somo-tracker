import { listGuardians, getGuardian } from "./guardians.api";
import { guardianKeys } from "./guardians.keys";

/**
 * guardianOptions returns the canonical TanStack Query options for guardian queries.
 */
export function guardianOptions() {
  return {
    list: () => ({
      queryKey: guardianKeys.list(),
      queryFn: () =>
        listGuardians({
          cursor: null,
          limit: 20,
          sorting: [{ id: "full_name", desc: false }],
          filters: {},
        }),
      staleTime: 5 * 60 * 1000,
    }),
    detail: (id: string) => ({
      queryKey: guardianKeys.detail(id),
      queryFn: () => getGuardian(id),
      enabled: !!id,
      staleTime: 5 * 60 * 1000,
    }),
  };
}
