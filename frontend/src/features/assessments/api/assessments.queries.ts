import {
  listAssessments,
  getAssessment,
} from "./assessments.api";
import {
  listAssessmentResults,
} from "./assessment-results.api";
import { assessmentKeys, assessmentResultKeys } from "./assessments.keys";

/**
 * assessmentOptions returns the canonical TanStack Query options for assessment queries.
 */
export function assessmentOptions() {
  return {
    list: (params: {
      class_id?: string;
      subject_id?: string;
      assessment_type_id?: string;
      academic_term_id?: string;
      limit?: number;
      offset?: number;
    }) => ({
      queryKey: [...assessmentKeys.list(), params],
      queryFn: () => listAssessments(params),
      staleTime: 5 * 60 * 1000,
    }),
    detail: (id: string) => ({
      queryKey: assessmentKeys.detail(id),
      queryFn: () => getAssessment(id),
      enabled: !!id,
      staleTime: 5 * 60 * 1000,
    }),
  };
}

/**
 * assessmentResultOptions returns the canonical TanStack Query options for
 * assessment results queries.
 */
export function assessmentResultOptions() {
  return {
    list: (params: {
      assessment_id?: string;
      student_id?: string;
      limit?: number;
      offset?: number;
    }) => ({
      queryKey: [...assessmentResultKeys.list(), params],
      queryFn: () => listAssessmentResults(params),
      staleTime: 5 * 60 * 1000,
    }),
  };
}
