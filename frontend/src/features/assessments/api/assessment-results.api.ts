import type { components } from "@/lib/generated/api";

export type AssessmentResult =
  components["schemas"]["service.AssessmentResultResponse"];
export type AssessmentResultListResponse =
  components["schemas"]["service.AssessmentResultListResponse"];
export type EnterResultRequest =
  components["schemas"]["service.EnterResultRequest"];

interface ListAssessmentResultsParams {
  assessment_id?: string;
  student_id?: string;
  limit?: number;
  offset?: number;
}

export async function listAssessmentResults(
  params: ListAssessmentResultsParams = {},
): Promise<AssessmentResultListResponse> {
  const searchParams = new URLSearchParams();
  if (params.assessment_id) searchParams.set("assessment_id", params.assessment_id);
  if (params.student_id) searchParams.set("student_id", params.student_id);
  if (params.limit) searchParams.set("limit", String(params.limit));
  if (params.offset) searchParams.set("offset", String(params.offset));

  const res = await fetch(`/api/v1/assessment-results?${searchParams.toString()}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch assessment results");
  }

  return res.json();
}

export async function enterResult(input: EnterResultRequest): Promise<AssessmentResult> {
  const res = await fetch("/api/v1/assessment-results", {
    method: "POST",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });

  if (!res.ok) {
    throw new Error("Failed to enter assessment result");
  }

  return res.json();
}
