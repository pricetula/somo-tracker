import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createAcademicYear,
  updateAcademicYear,
  lockAcademicYear,
  unlockAcademicYear,
} from "../api/academic-years.api";
import { academicYearOptions } from "../api/academic-years.queries";

export function useAcademicYears() {
  return useQuery(academicYearOptions().list());
}

export function useCreateAcademicYear() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: {
      year_label: string;
      start_date: string;
      end_date: string;
      is_active?: boolean;
      is_locked?: boolean;
    }) => createAcademicYear(input),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: academicYearOptions().list().queryKey,
      });
      queryClient.invalidateQueries({
        queryKey: academicYearOptions().active().queryKey,
      });
    },
  });
}

export function useUpdateAcademicYear() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: {
      id: string;
      year_label?: string;
      start_date?: string;
      end_date?: string;
      is_active?: boolean;
      is_locked?: boolean;
    }) => updateAcademicYear(input.id, input),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: academicYearOptions().list().queryKey,
      });
      queryClient.invalidateQueries({
        queryKey: academicYearOptions().active().queryKey,
      });
    },
  });
}

export function useLockAcademicYear() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => lockAcademicYear(id),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: academicYearOptions().list().queryKey,
      });
      queryClient.invalidateQueries({
        queryKey: academicYearOptions().active().queryKey,
      });
    },
  });
}

export function useUnlockAcademicYear() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => unlockAcademicYear(id),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: academicYearOptions().list().queryKey,
      });
      queryClient.invalidateQueries({
        queryKey: academicYearOptions().active().queryKey,
      });
    },
  });
}

export function useAcademicYear(id: string) {
  return useQuery(academicYearOptions().detail(id));
}

export function useActiveAcademicYear() {
  return useQuery(academicYearOptions().active());
}
