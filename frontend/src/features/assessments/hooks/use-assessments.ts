import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createAssessment,
  deleteAssessment,
  getAssessment,
  listAssessments,
  updateAssessment,
} from "../api/assessments.api";
import {
  enterResult,
  listAssessmentResults,
} from "../api/assessment-results.api";
import { assessmentKeys, assessmentResultKeys } from "../api/assessments.keys";

export function useAssessments(params: {
  class_id?: string;
  subject_id?: string;
  assessment_type_id?: string;
  academic_term_id?: string;
  limit?: number;
  offset?: number;
}) {
  return useQuery({
    queryKey: [...assessmentKeys.list(), params],
    queryFn: () => listAssessments(params),
    staleTime: 5 * 60 * 1000,
  });
}

export function useAssessment(id: string) {
  return useQuery({
    queryKey: assessmentKeys.detail(id),
    queryFn: () => getAssessment(id),
    enabled: !!id,
    staleTime: 5 * 60 * 1000,
  });
}

export function useCreateAssessment() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: Parameters<typeof createAssessment>[0]) =>
      createAssessment(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: assessmentKeys.list() });
    },
  });
}

export function useUpdateAssessment() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({
      id,
      input,
    }: {
      id: string;
      input: Parameters<typeof updateAssessment>[1];
    }) => updateAssessment(id, input),
    onSuccess: (_, { id }) => {
      queryClient.invalidateQueries({ queryKey: assessmentKeys.detail(id) });
      queryClient.invalidateQueries({ queryKey: assessmentKeys.list() });
    },
  });
}

export function useDeleteAssessment() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => deleteAssessment(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: assessmentKeys.list() });
    },
  });
}

export function useAssessmentResults(params: {
  assessment_id?: string;
  student_id?: string;
  limit?: number;
  offset?: number;
}) {
  return useQuery({
    queryKey: [...assessmentResultKeys.list(), params],
    queryFn: () => listAssessmentResults(params),
    staleTime: 5 * 60 * 1000,
  });
}

export function useEnterResult() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: Parameters<typeof enterResult>[0]) =>
      enterResult(input),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({
        queryKey: assessmentResultKeys.list(),
      });
      if (variables.assessment_id) {
        queryClient.invalidateQueries({
          queryKey: assessmentKeys.detail(variables.assessment_id),
        });
      }
    },
  });
}
