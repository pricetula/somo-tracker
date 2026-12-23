import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { listAdmins, getAdmin } from "../api/admin.api";
import { adminKeys } from "../api/admin.keys";

export function useAdmins() {
  return useQuery({
    queryKey: adminKeys.list(),
    queryFn: () =>
      listAdmins({
        cursor: null,
        limit: 20,
        sorting: [{ id: "created_at", desc: true }],
        filters: {},
      }),
    staleTime: 5 * 60 * 1000,
  });
}

export function useAdmin(id: string) {
  return useQuery({
    queryKey: adminKeys.detail(id),
    queryFn: () => getAdmin(id),
    enabled: !!id,
    staleTime: 5 * 60 * 1000,
  });
}
