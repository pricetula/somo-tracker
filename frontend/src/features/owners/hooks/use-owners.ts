import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { listOwners, getOwner } from "../api/owner.api";
import { ownerKeys } from "../api/owner.keys";

export function useOwners() {
  return useQuery({
    queryKey: ownerKeys.list(),
    queryFn: () =>
      listOwners({
        cursor: null,
        limit: 20,
        sorting: [{ id: "created_at", desc: true }],
        filters: {},
      }),
    staleTime: 5 * 60 * 1000,
  });
}

export function useOwner(id: string) {
  return useQuery({
    queryKey: ownerKeys.detail(id),
    queryFn: () => getOwner(id),
    enabled: !!id,
    staleTime: 5 * 60 * 1000,
  });
}
