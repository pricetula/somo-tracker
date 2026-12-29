import {
  listAcademicTerms,
  getAcademicTerm,
  getActiveAcademicTerm,
} from "./academic-terms.api";
import { academicTermKeys } from "./academic-terms.keys";

/**
 * academicTermOptions returns the canonical TanStack Query options for academic term queries.
 */
export function academicTermOptions() {
  return {
    list: (yearId: string) => ({
      queryKey: [...academicTermKeys.all, "list", yearId] as const,
      queryFn: () =>
        listAcademicTerms({
          yearId,
          cursor: null,
          limit: 20,
          sorting: [{ id: "sort_order", desc: false }],
          filters: {},
        }),
      staleTime: 5 * 60 * 1000,
    }),
    detail: (id: string) => ({
      queryKey: academicTermKeys.detail(id),
      queryFn: () => getAcademicTerm(id),
      enabled: !!id,
      staleTime: 5 * 60 * 1000,
    }),
    active: (yearId: string) => ({
      queryKey: [...academicTermKeys.all, "active", yearId] as const,
      queryFn: () => getActiveAcademicTerm(yearId),
      staleTime: 5 * 60 * 1000,
    }),
  };
}
