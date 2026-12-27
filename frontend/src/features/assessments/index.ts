export {
  listAssessments,
  getAssessment,
  createAssessment,
  updateAssessment,
  deleteAssessment,
} from "./api/assessments.api";
export type { Assessment } from "./api/assessments.api";

export {
  listAssessmentResults,
  enterResult,
} from "./api/assessment-results.api";
export type { AssessmentResult } from "./api/assessment-results.api";

export { assessmentKeys, assessmentResultKeys } from "./api/assessments.keys";

export {
  useAssessments,
  useAssessment,
  useCreateAssessment,
  useUpdateAssessment,
  useDeleteAssessment,
  useAssessmentResults,
  useEnterResult,
} from "./hooks/use-assessments";
