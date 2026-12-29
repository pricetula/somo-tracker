import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createAssessment,
  deleteAssessment,
  updateAssessment,
} from "../api/assessments.api";
import {
  enterResult,
} from "../api/assessment-results.api";
import { assessmentOptions, assessmentResultOptions } from "../api/assessments.queries";

export function useAssessments(params: {
  class_id?: string;
  subject_id?: string;
  assessment_type_id?: string;
  academic_term_id?: string;
  limit?: number;
  offset?: number;
}) {
  return useQuery(assessmentOptions().list(params));
}

export function useAssessment(id: string) {
  return useQuery(assessmentOptions().detail(id));
}

export function useCreateAssessment() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: Parameters<typeof createAssessment>[0]) =>
      createAssessment(input),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: assessmentOptions().list({}).queryKey,
      });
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
      queryClient.invalidateQueries({
        queryKey: assessmentOptions().detail(id).queryKey,
      });
      queryClient.invalidateQueries({
        queryKey: assessmentOptions().list({}).queryKey,
      });
    },
  });
}

export function useDeleteAssessment() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => deleteAssessment(id),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: assessmentOptions().list({}).queryKey,
      });
    },
  });
}

export function useAssessmentResults(params: {
  assessment_id?: string;
  student_id?: string;
  limit?: number;
  offset?: number;
}) {
  return useQuery(assessmentResultOptions().list(params));
}

export function useEnterResult() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: Parameters<typeof enterResult>[0]) =>
      enterResult(input),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({
        queryKey: assessmentResultOptions().list({}).queryKey,
      });
      if (variables.assessment_id) {
        queryClient.invalidateQueries({
          queryKey: assessmentOptions().detail(variables.assessment_id).queryKey,
        });
      }
    },
  });
}
