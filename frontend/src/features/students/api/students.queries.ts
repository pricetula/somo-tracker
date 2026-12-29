import { listStudents } from "./students.api";
import { studentKeys } from "./students.keys";

/**
 * studentOptions returns the canonical TanStack Query options for student queries.
 */
export function studentOptions() {
  return {
    list: () => ({
      queryKey: studentKeys.list(),
      queryFn: () =>
        listStudents({
          cursor: null,
          limit: 20,
          sorting: [{ id: "created_at", desc: true }],
          filters: {},
        }),
      staleTime: 5 * 60 * 1000,
    }),
  };
}
