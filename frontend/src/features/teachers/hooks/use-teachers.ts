import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createTeacher,
  deleteTeacher,
  updateTeacher,
} from "../api/teachers.api";
import { teacherOptions } from "../api/teachers.queries";

export function useTeachers() {
  return useQuery(teacherOptions().list());
}

export function useCreateTeacher() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: {
      employee_number: string;
      full_name: string;
    }) => createTeacher(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: teacherOptions().list().queryKey });
    },
  });
}

export function useUpdateTeacher() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: {
      id: string;
      employee_number?: string;
      full_name?: string;
    }) => updateTeacher(input.id, input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: teacherOptions().list().queryKey });
    },
  });
}

export function useDeleteTeacher() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => deleteTeacher(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: teacherOptions().list().queryKey });
    },
  });
}

export function useTeacher(id: string) {
  return useQuery(teacherOptions().detail(id));
}
