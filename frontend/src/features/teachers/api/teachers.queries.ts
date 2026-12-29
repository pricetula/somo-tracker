import { listTeachers, getTeacher } from "./teachers.api";
import { teacherKeys } from "./teachers.keys";

/**
 * teacherOptions returns the canonical TanStack Query options for teacher queries.
 */
export function teacherOptions() {
  return {
    list: () => ({
      queryKey: teacherKeys.list(),
      queryFn: () =>
        listTeachers({
          cursor: null,
          limit: 20,
          sorting: [{ id: "full_name", desc: false }],
          filters: {},
        }),
      staleTime: 5 * 60 * 1000,
    }),
    detail: (id: string) => ({
      queryKey: teacherKeys.detail(id),
      queryFn: () => getTeacher(id),
      enabled: !!id,
      staleTime: 5 * 60 * 1000,
    }),
  };
}
