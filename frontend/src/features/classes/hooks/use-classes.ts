import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createGradeYear,
  createStream,
  createClass,
  listGradeYears,
  listStreams,
  listClasses,
} from "../api/classes.api";
import { classKeys } from "../api/classes.keys";

export function useGradeYears() {
  return useQuery({
    queryKey: classKeys.gradeYears(),
    queryFn: () =>
      listGradeYears({
        cursor: null,
        limit: 20,
        sorting: [{ id: "grade_number", desc: false }],
        filters: {},
      }),
    staleTime: 5 * 60 * 1000,
  });
}

export function useCreateGradeYear() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: {
      education_level_id: string;
      grade_name: string;
      grade_number: number;
    }) => createGradeYear(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: classKeys.gradeYears() });
    },
  });
}

export function useStreams() {
  return useQuery({
    queryKey: classKeys.streams(),
    queryFn: () =>
      listStreams({
        cursor: null,
        limit: 20,
        sorting: [{ id: "sort_order", desc: false }],
        filters: {},
      }),
    staleTime: 5 * 60 * 1000,
  });
}

export function useCreateStream() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: { name: string; sort_order?: number }) =>
      createStream(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: classKeys.streams() });
    },
  });
}

export function useClasses() {
  return useQuery({
    queryKey: classKeys.classes(),
    queryFn: () =>
      listClasses({
        cursor: null,
        limit: 20,
        sorting: [{ id: "class_name", desc: false }],
        filters: {},
      }),
    staleTime: 5 * 60 * 1000,
  });
}

export function useCreateClass() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: {
      grade_year_id: string;
      stream_id: string;
      class_name: string;
    }) => createClass(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: classKeys.classes() });
    },
  });
}
