import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { listViewers, getViewer } from "../api/viewer.api";
import { viewerKeys } from "../api/viewer.keys";

export function useViewers() {
  return useQuery({
    queryKey: viewerKeys.list(),
    queryFn: () =>
      listViewers({
        cursor: null,
        limit: 20,
        sorting: [{ id: "created_at", desc: true }],
        filters: {},
      }),
    staleTime: 5 * 60 * 1000,
  });
}

export function useViewer(id: string) {
  return useQuery({
    queryKey: viewerKeys.detail(id),
    queryFn: () => getViewer(id),
    enabled: !!id,
    staleTime: 5 * 60 * 1000,
  });
}
