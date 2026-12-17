import type { components } from "@/lib/generated/api";

export type SchoolResponse = components["schemas"]["service.SchoolResponse"];
export type SchoolListResponse = components["schemas"]["service.SchoolListResponse"];

/**
 * Frontend-facing school type (camelCase) used by forms and components.
 */
export interface School {
  id: any;
  organizationId: string;
  name: string;
  status: string;
  createdAt: string;
  updatedAt: string;
}

export function mapSchool(school: SchoolResponse): School {
  return {
    id: school.id ?? "",
    organizationId: school.organization_id ?? "",
    name: school.name ?? "",
    status: school.status ?? "",
    createdAt: school.created_at ?? "",
    updatedAt: school.updated_at ?? "",
  };
}
