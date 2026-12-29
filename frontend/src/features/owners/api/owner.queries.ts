import { listOwners, getOwner } from "./owner.api";
import { ownerKeys } from "./owner.keys";

/**
 * ownerOptions returns the canonical TanStack Query options for owner queries.
 */
export function ownerOptions() {
  return {
    list: () => ({
      queryKey: ownerKeys.list(),
      queryFn: () =>
        listOwners({
          cursor: null,
          limit: 20,
          sorting: [{ id: "created_at", desc: true }],
          filters: {},
        }),
      staleTime: 5 * 60 * 1000,
    }),
    detail: (id: string) => ({
      queryKey: ownerKeys.detail(id),
      queryFn: () => getOwner(id),
      enabled: !!id,
      staleTime: 5 * 60 * 1000,
    }),
  };
}
