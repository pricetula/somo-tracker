import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createStudent,
  deleteStudents,
  enrollStudents,
} from "../api/students.api";
import { studentOptions } from "../api/students.queries";

export function useStudents() {
  return useQuery(studentOptions().list());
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
      queryClient.invalidateQueries({
        queryKey: studentOptions().list().queryKey,
      });
    },
  });
}

export function useDeleteStudents() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (ids: string[]) => deleteStudents(ids),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: studentOptions().list().queryKey,
      });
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
      queryClient.invalidateQueries({
        queryKey: studentOptions().list().queryKey,
      });
    },
  });
}
