import { listAcademicYears, getAcademicYear, getActiveAcademicYear } from "./academic-years.api";
import { academicYearKeys } from "./academic-years.keys";

/**
 * academicYearOptions returns the canonical TanStack Query options for academic year queries.
 */
export function academicYearOptions() {
  return {
    list: () => ({
      queryKey: academicYearKeys.list(),
      queryFn: () =>
        listAcademicYears({
          cursor: null,
          limit: 20,
          sorting: [{ id: "start_date", desc: true }],
          filters: {},
        }),
      staleTime: 5 * 60 * 1000,
    }),
    detail: (id: string) => ({
      queryKey: academicYearKeys.detail(id),
      queryFn: () => getAcademicYear(id),
      enabled: !!id,
      staleTime: 5 * 60 * 1000,
    }),
    active: () => ({
      queryKey: [...academicYearKeys.all, "active"] as const,
      queryFn: () => getActiveAcademicYear(),
      staleTime: 5 * 60 * 1000,
    }),
  };
}
