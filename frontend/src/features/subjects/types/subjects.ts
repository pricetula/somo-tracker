import type { components } from "@/lib/generated/api";

/**
 * Generated wire-format types (snake_case) from the OpenAPI contract.
 * Do not edit by hand — regenerated from backend/docs/swagger.json.
 */
export type SystemSubjectResponse =
  components["schemas"]["handler.SystemSubjectResponse"];
export type SystemSubjectListResponse =
  components["schemas"]["handler.SystemSubjectListResponse"];
export type SchoolSubjectWithLevelResponse =
  components["schemas"]["handler.SchoolSubjectWithLevelResponse"];
export type SchoolSubjectResponse =
  components["schemas"]["service.SchoolSubjectResponse"];
export type SchoolSubjectInput =
  components["schemas"]["service.SchoolSubjectInput"];

/**
 * Frontend-facing system subject type (camelCase) used by forms and components.
 */
export interface SystemSubject {
  id: string;
  code: string;
  name: string;
  isCompulsoryDefault: boolean;
  levelName: string;
  levelSortOrder: number;
  createdAt: string;
}

/**
 * Frontend-facing school subject type (camelCase) with education level info.
 */
export interface SchoolSubjectWithLevel {
  id: string;
  schoolId: string;
  educationLevelId: string;
  code: string;
  name: string;
  isCompulsory: boolean;
  isActive: boolean;
  createdAt: string;
  levelName: string;
  levelSortOrder: number;
}

/**
 * Frontend-facing school subject type (camelCase) for create/update operations.
 */
export interface SchoolSubject {
  id: string;
  schoolId: string;
  educationLevelId: string;
  code: string;
  name: string;
  isCompulsory: boolean;
  isActive: boolean;
  createdAt: string;
}

/**
 * Input type for creating/updating a school subject.
 */
export interface CreateSchoolSubjectInput {
  educationLevelId: string;
  code: string;
  name: string;
  isCompulsory: boolean;
  isActive: boolean;
}

/**
 * Input type for updating school subject flags.
 */
export interface UpdateSchoolSubjectFlagsInput {
  isCompulsory?: boolean;
  isActive?: boolean;
}