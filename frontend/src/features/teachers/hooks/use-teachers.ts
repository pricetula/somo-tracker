import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createTeacher,
  deleteTeacher,
  getTeacher,
  listTeachers,
  updateTeacher,
} from "../api/teachers.api";
import { teacherKeys } from "../api/teachers.keys";

export function useTeachers() {
  return useQuery({
    queryKey: teacherKeys.list(),
    queryFn: () =>
      listTeachers({
        cursor: null,
        limit: 20,
        sorting: [{ id: "full_name", desc: false }],
        filters: {},
      }),
    staleTime: 5 * 60 * 1000,
  });
}

export function useCreateTeacher() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: {
      employee_number: string;
      full_name: string;
    }) => createTeacher(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: teacherKeys.list() });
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
      queryClient.invalidateQueries({ queryKey: teacherKeys.list() });
    },
  });
}

export function useDeleteTeacher() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => deleteTeacher(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: teacherKeys.list() });
    },
  });
}

export function useTeacher(id: string) {
  return useQuery({
    queryKey: teacherKeys.detail(id),
    queryFn: () => getTeacher(id),
    enabled: !!id,
    staleTime: 5 * 60 * 1000,
  });
}
