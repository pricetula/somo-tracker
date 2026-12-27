import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(
  req: Request,
  { params }: { params: Promise<{ subjectId: string }> },
) {
  const { subjectId } = await params;
  return apiRequest(`/api/v1/school-subjects/${subjectId}`, { method: "GET" }, req);
}

export async function PATCH(
  req: Request,
  { params }: { params: Promise<{ subjectId: string }> },
) {
  const { subjectId } = await params;
  return apiRequest(
    `/api/v1/school-subjects/${subjectId}`,
    await proxyBodyInit(req, "PATCH"),
    req,
  );
}