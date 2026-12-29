import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createSchool, deleteSchool, setActiveSchool } from "../api/schools.api";
import { schoolOptions } from "../api/schools.queries";

export function useSchools() {
  return useQuery(schoolOptions().list());
}

export function useCreateSchool() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: { name: string; countryId?: string; educationSystemId?: string }) =>
      createSchool(input),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: schoolOptions().list().queryKey,
      });
    },
  });
}

export function useDeleteSchool() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (schoolId: string) => deleteSchool(schoolId),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: schoolOptions().list().queryKey,
      });
    },
  });
}

export function useSetActiveSchool() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (schoolId: string) => setActiveSchool(schoolId),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: schoolOptions().list().queryKey,
      });
    },
  });
}
