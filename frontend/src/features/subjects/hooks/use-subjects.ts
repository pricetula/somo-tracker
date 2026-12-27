import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  listSystemSubjects,
  listSchoolSubjects,
  getSchoolSubject,
  createSchoolSubject,
  updateSchoolSubjectFlags,
} from "../api/subjects.api";
import { subjectKeys } from "../api/subjects.keys";
import type { SystemSubject, SchoolSubject, SchoolSubjectWithLevel, CreateSchoolSubjectInput, UpdateSchoolSubjectFlagsInput } from "../types/subjects";

/**
 * useSystemSubjects fetches all system-level subjects for an education system.
 */
export function useSystemSubjects(educationSystemId: string) {
  return useQuery<SystemSubject[], Error>({
    queryKey: subjectKeys.system.list(educationSystemId),
    queryFn: () => listSystemSubjects(educationSystemId),
    enabled: !!educationSystemId,
    staleTime: 5 * 60 * 1000, // 5 minutes
  });
}

/**
 * useSchoolSubjects fetches all active subjects for the active school.
 */
export function useSchoolSubjects(educationLevelId?: string) {
  return useQuery<SchoolSubjectWithLevel[], Error>({
    queryKey: subjectKeys.school.list(educationLevelId),
    queryFn: () =>
      listSchoolSubjects({
        cursor: null,
        limit: 50,
        sorting: [],
        filters: educationLevelId ? { levelName: educationLevelId } : {},
      }).then((r) => r.data),
    staleTime: 2 * 60 * 1000, // 2 minutes
  });
}

/**
 * useSchoolSubject fetches a single school subject by ID.
 */
export function useSchoolSubject(subjectId: string) {
  return useQuery<SchoolSubjectWithLevel, Error>({
    queryKey: subjectKeys.school.detail(subjectId),
    queryFn: () => getSchoolSubject(subjectId),
    enabled: !!subjectId,
    staleTime: 2 * 60 * 1000,
  });
}

/**
 * useCreateSchoolSubject creates a new school subject.
 */
export function useCreateSchoolSubject() {
  const queryClient = useQueryClient();

  return useMutation<SchoolSubject, Error, CreateSchoolSubjectInput>({
    mutationFn: createSchoolSubject,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: subjectKeys.school.all });
    },
  });
}

/**
 * useUpdateSchoolSubjectFlags updates the compulsory/active flags of a school subject.
 */
export function useUpdateSchoolSubjectFlags() {
  const queryClient = useQueryClient();

  return useMutation<{ ok: boolean }, Error, { subjectId: string; input: UpdateSchoolSubjectFlagsInput }>({
    mutationFn: ({ subjectId, input }) => updateSchoolSubjectFlags(subjectId, input),
    onSuccess: (_data, variables) => {
      queryClient.invalidateQueries({ queryKey: subjectKeys.school.all });
      queryClient.invalidateQueries({ queryKey: subjectKeys.school.detail(variables.subjectId) });
    },
  });
}