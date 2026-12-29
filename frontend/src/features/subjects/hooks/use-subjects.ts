import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  createSchoolSubject,
  updateSchoolSubjectFlags,
} from "../api/subjects.api";
import { subjectOptions } from "../api/subjects.queries";
import type { SystemSubject, SchoolSubject, SchoolSubjectWithLevel, CreateSchoolSubjectInput, UpdateSchoolSubjectFlagsInput } from "../types/subjects";

/**
 * useSystemSubjects fetches all system-level subjects for an education system.
 */
export function useSystemSubjects(educationSystemId: string) {
  return useQuery<SystemSubject[], Error>(
    subjectOptions().system.list(educationSystemId),
  );
}

/**
 * useSchoolSubjects fetches all active subjects for the active school.
 */
export function useSchoolSubjects(educationLevelId?: string) {
  return useQuery<SchoolSubjectWithLevel[], Error>(
    subjectOptions().school.list(educationLevelId),
  );
}

/**
 * useSchoolSubject fetches a single school subject by ID.
 */
export function useSchoolSubject(subjectId: string) {
  return useQuery<SchoolSubjectWithLevel, Error>(
    subjectOptions().school.detail(subjectId),
  );
}

/**
 * useCreateSchoolSubject creates a new school subject.
 */
export function useCreateSchoolSubject() {
  const queryClient = useQueryClient();

  return useMutation<SchoolSubject, Error, CreateSchoolSubjectInput>({
    mutationFn: createSchoolSubject,
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: subjectOptions().school.list().queryKey,
      });
    },
  });
}

/**
 * useUpdateSchoolSubjectFlags updates the compulsory/active flags of a school subject.
 */
export function useUpdateSchoolSubjectFlags() {
  const queryClient = useQueryClient();

  return useMutation<
    { ok: boolean },
    Error,
    { subjectId: string; input: UpdateSchoolSubjectFlagsInput }
  >({
    mutationFn: ({ subjectId, input }) => updateSchoolSubjectFlags(subjectId, input),
    onSuccess: (_data, variables) => {
      queryClient.invalidateQueries({
        queryKey: subjectOptions().school.list().queryKey,
      });
      queryClient.invalidateQueries({
        queryKey: subjectOptions().school.detail(variables.subjectId).queryKey,
      });
    },
  });
}