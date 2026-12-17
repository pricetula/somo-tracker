import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createSchool, deleteSchool, listSchools, setActiveSchool } from "../api/schools.api";
import { schoolKeys } from "../api/schools.keys";

export function useSchools() {
  return useQuery({
    queryKey: schoolKeys.list(),
    queryFn: listSchools,
    staleTime: 5 * 60 * 1000,
  });
}

export function useCreateSchool() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: { name: string; countryId?: string; educationSystemId?: string }) =>
      createSchool(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: schoolKeys.list() });
    },
  });
}

export function useDeleteSchool() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (schoolId: string) => deleteSchool(schoolId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: schoolKeys.list() });
    },
  });
}

export function useSetActiveSchool() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (schoolId: string) => setActiveSchool(schoolId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: schoolKeys.list() });
    },
  });
}
