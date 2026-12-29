import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createGradeYear,
  createStream,
  createClass,
} from "../api/classes.api";
import { classOptions } from "../api/classes.queries";

export function useGradeYears() {
  return useQuery(classOptions().gradeYears());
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
      queryClient.invalidateQueries({
        queryKey: classOptions().gradeYears().queryKey,
      });
    },
  });
}

export function useStreams() {
  return useQuery(classOptions().streams());
}

export function useCreateStream() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: { name: string; sort_order?: number }) =>
      createStream(input),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: classOptions().streams().queryKey,
      });
    },
  });
}

export function useClasses() {
  return useQuery(classOptions().classes());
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
      queryClient.invalidateQueries({
        queryKey: classOptions().classes().queryKey,
      });
    },
  });
}
