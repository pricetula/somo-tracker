import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createGuardian,
  deleteGuardian,
  getGuardian,
  linkStudentGuardian,
  listGuardians,
  unlinkStudentGuardian,
  updateGuardian,
} from "../api/guardians.api";
import { guardianKeys } from "../api/guardians.keys";

export function useGuardians() {
  return useQuery({
    queryKey: guardianKeys.list(),
    queryFn: () =>
      listGuardians({
        cursor: null,
        limit: 20,
        sorting: [{ id: "full_name", desc: false }],
        filters: {},
      }),
    staleTime: 5 * 60 * 1000,
  });
}

export function useCreateGuardian() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: {
      full_name: string;
      phone: string;
      email?: string;
      relationship: string;
      address?: string;
      is_emergency_contact?: boolean;
    }) => createGuardian(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: guardianKeys.list() });
    },
  });
}

export function useUpdateGuardian() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: {
      id: string;
      full_name?: string;
      phone?: string;
      email?: string;
      relationship?: string;
      address?: string;
      is_emergency_contact?: boolean;
    }) => updateGuardian(input.id, input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: guardianKeys.list() });
    },
  });
}

export function useDeleteGuardian() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => deleteGuardian(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: guardianKeys.list() });
    },
  });
}

export function useLinkStudentGuardian() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: {
      student_id: string;
      guardian_id: string;
      is_primary?: boolean;
    }) => linkStudentGuardian(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: guardianKeys.studentGuardians() });
    },
  });
}

export function useUnlinkStudentGuardian() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => unlinkStudentGuardian(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: guardianKeys.studentGuardians() });
    },
  });
}

export function useGuardian(id: string) {
  return useQuery({
    queryKey: guardianKeys.detail(id),
    queryFn: () => getGuardian(id),
    enabled: !!id,
    staleTime: 5 * 60 * 1000,
  });
}
