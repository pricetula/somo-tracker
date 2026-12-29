import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createAcademicTerm,
  updateAcademicTerm,
  lockAcademicTerm,
  unlockAcademicTerm,
} from "../api/academic-terms.api";
import { academicTermOptions } from "../api/academic-terms.queries";
import { academicTermKeys } from "../api/academic-terms.keys";

export function useAcademicTerms(yearId: string) {
  return useQuery(academicTermOptions().list(yearId));
}

export function useCreateAcademicTerm() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: {
      year_id: string;
      term_name: string;
      start_date: string;
      end_date: string;
      sort_order: number;
      is_active?: boolean;
      is_locked?: boolean;
    }) => createAcademicTerm(input),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: academicTermKeys.all,
      });
    },
  });
}

export function useUpdateAcademicTerm() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: {
      id: string;
      year_id?: string;
      term_name?: string;
      start_date?: string;
      end_date?: string;
      sort_order?: number;
      is_active?: boolean;
      is_locked?: boolean;
    }) => updateAcademicTerm(input.id, input),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: academicTermKeys.all,
      });
    },
  });
}

export function useLockAcademicTerm() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => lockAcademicTerm(id),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: academicTermKeys.all,
      });
    },
  });
}

export function useUnlockAcademicTerm() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => unlockAcademicTerm(id),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: academicTermKeys.all,
      });
    },
  });
}

export function useAcademicTerm(id: string) {
  return useQuery(academicTermOptions().detail(id));
}

export function useActiveAcademicTerm(yearId: string) {
  return useQuery(academicTermOptions().active(yearId));
}
