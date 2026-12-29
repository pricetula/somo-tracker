import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createGuardian,
  deleteGuardian,
  linkStudentGuardian,
  unlinkStudentGuardian,
  updateGuardian,
} from "../api/guardians.api";
import { guardianOptions } from "../api/guardians.queries";

export function useGuardians() {
  return useQuery(guardianOptions().list());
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
      queryClient.invalidateQueries({
        queryKey: guardianOptions().list().queryKey,
      });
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
      queryClient.invalidateQueries({
        queryKey: guardianOptions().list().queryKey,
      });
    },
  });
}

export function useDeleteGuardian() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => deleteGuardian(id),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: guardianOptions().list().queryKey,
      });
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
      queryClient.invalidateQueries({
        queryKey: guardianOptions().list().queryKey,
      });
    },
  });
}

export function useUnlinkStudentGuardian() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => unlinkStudentGuardian(id),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: guardianOptions().list().queryKey,
      });
    },
  });
}

export function useGuardian(id: string) {
  return useQuery(guardianOptions().detail(id));
}
