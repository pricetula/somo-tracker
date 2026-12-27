import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function PATCH(
  req: Request,
  { params }: { params: Promise<{ subjectId: string }> },
) {
  const { subjectId } = await params;
  return apiRequest(
    `/api/v1/schools/subjects/${subjectId}`,
    await proxyBodyInit(req, "PATCH"),
    req,
  );
}