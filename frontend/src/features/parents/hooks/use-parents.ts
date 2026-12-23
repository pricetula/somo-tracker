import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { listParents, getParent } from "../api/parents.api";
import { parentKeys } from "../api/parents.keys";

export function useParents() {
  return useQuery({
    queryKey: parentKeys.list(),
    queryFn: () =>
      listParents({
        cursor: null,
        limit: 20,
        sorting: [{ id: "created_at", desc: true }],
        filters: {},
      }),
    staleTime: 5 * 60 * 1000,
  });
}

export function useParent(id: string) {
  return useQuery({
    queryKey: parentKeys.detail(id),
    queryFn: () => getParent(id),
    enabled: !!id,
    staleTime: 5 * 60 * 1000,
  });
}
