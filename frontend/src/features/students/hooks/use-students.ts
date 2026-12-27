import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createStudent,
  deleteStudents,
  enrollStudents,
  listStudents,
} from "../api/students.api";
import { studentKeys } from "../api/students.keys";

export function useStudents() {
  return useQuery({
    queryKey: studentKeys.list(),
    queryFn: () => listStudents({
      cursor: null,
      limit: 20,
      sorting: [{ id: "created_at", desc: true }],
      filters: {},
    }),
    staleTime: 5 * 60 * 1000,
  });
}

export function useCreateStudent() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: {
      admission_number: string;
      full_name: string;
      date_of_birth?: string;
    }) => createStudent(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: studentKeys.list() });
    },
  });
}

export function useDeleteStudents() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (ids: string[]) => deleteStudents(ids),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: studentKeys.list() });
    },
  });
}

export function useEnrollStudents() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: {
      student_ids: string[];
      class_id: string;
      academic_year_id: string;
    }) => enrollStudents({
      studentIds: input.student_ids,
      classId: input.class_id,
      academicYearId: input.academic_year_id,
    }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: studentKeys.list() });
    },
  });
}
