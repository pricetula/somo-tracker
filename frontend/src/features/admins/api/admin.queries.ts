import { listAdmins, getAdmin } from "./admin.api";
import { adminKeys } from "./admin.keys";

/**
 * adminOptions returns the canonical TanStack Query options for admin queries.
 */
export function adminOptions() {
  return {
    list: () => ({
      queryKey: adminKeys.list(),
      queryFn: () =>
        listAdmins({
          cursor: null,
          limit: 20,
          sorting: [{ id: "created_at", desc: true }],
          filters: {},
        }),
      staleTime: 5 * 60 * 1000,
    }),
    detail: (id: string) => ({
      queryKey: adminKeys.detail(id),
      queryFn: () => getAdmin(id),
      enabled: !!id,
      staleTime: 5 * 60 * 1000,
    }),
  };
}
