import type { components } from "@/lib/generated/api";

export type Assessment = components["schemas"]["service.AssessmentResponse"];
export type AssessmentListResponse =
  components["schemas"]["service.AssessmentListResponse"];
export type CreateAssessmentRequest =
  components["schemas"]["service.CreateAssessmentRequest"];
export type UpdateAssessmentRequest =
  components["schemas"]["service.UpdateAssessmentRequest"];

interface ListAssessmentsParams {
  class_id?: string;
  subject_id?: string;
  assessment_type_id?: string;
  academic_term_id?: string;
  limit?: number;
  offset?: number;
}

export async function listAssessments(params: ListAssessmentsParams = {}): Promise<AssessmentListResponse> {
  const searchParams = new URLSearchParams();
  if (params.class_id) searchParams.set("class_id", params.class_id);
  if (params.subject_id) searchParams.set("subject_id", params.subject_id);
  if (params.assessment_type_id) searchParams.set("assessment_type_id", params.assessment_type_id);
  if (params.academic_term_id) searchParams.set("academic_term_id", params.academic_term_id);
  if (params.limit) searchParams.set("limit", String(params.limit));
  if (params.offset) searchParams.set("offset", String(params.offset));

  const res = await fetch(`/api/v1/assessments?${searchParams.toString()}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch assessments");
  }

  return res.json();
}

export async function getAssessment(id: string): Promise<Assessment> {
  const res = await fetch(`/api/v1/assessments/${id}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch assessment");
  }

  return res.json();
}

export async function createAssessment(input: CreateAssessmentRequest): Promise<Assessment> {
  const res = await fetch("/api/v1/assessments", {
    method: "POST",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });

  if (!res.ok) {
    throw new Error("Failed to create assessment");
  }

  return res.json();
}

export async function updateAssessment(
  id: string,
  input: UpdateAssessmentRequest,
): Promise<Assessment> {
  const res = await fetch(`/api/v1/assessments/${id}`, {
    method: "PATCH",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });

  if (!res.ok) {
    throw new Error("Failed to update assessment");
  }

  return res.json();
}

export async function deleteAssessment(id: string): Promise<void> {
  const res = await fetch(`/api/v1/assessments/${id}`, {
    method: "DELETE",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to delete assessment");
  }
}
