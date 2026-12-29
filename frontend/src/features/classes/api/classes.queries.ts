import {
  listGradeYears,
  listStreams,
  listClasses,
} from "./classes.api";
import { classKeys } from "./classes.keys";

/**
 * classOptions returns the canonical TanStack Query options for class queries.
 */
export function classOptions() {
  return {
    gradeYears: () => ({
      queryKey: classKeys.gradeYears(),
      queryFn: () =>
        listGradeYears({
          cursor: null,
          limit: 20,
          sorting: [{ id: "grade_number", desc: false }],
          filters: {},
        }),
      staleTime: 5 * 60 * 1000,
    }),
    streams: () => ({
      queryKey: classKeys.streams(),
      queryFn: () =>
        listStreams({
          cursor: null,
          limit: 20,
          sorting: [{ id: "sort_order", desc: false }],
          filters: {},
        }),
      staleTime: 5 * 60 * 1000,
    }),
    classes: () => ({
      queryKey: classKeys.classes(),
      queryFn: () =>
        listClasses({
          cursor: null,
          limit: 20,
          sorting: [{ id: "class_name", desc: false }],
          filters: {},
        }),
      staleTime: 5 * 60 * 1000,
    }),
  };
}
