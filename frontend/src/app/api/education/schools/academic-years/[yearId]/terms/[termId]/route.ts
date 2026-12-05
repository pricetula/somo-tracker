import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function PUT(
  req: Request,
  { params }: { params: Promise<{ yearId: string; termId: string }> },
) {
  const { yearId, termId } = await params;

  return apiRequest(
    `/api/v1/education/schools/academic-years/${encodeURIComponent(yearId)}/terms/${encodeURIComponent(termId)}`,
    await proxyBodyInit(req, "PUT"),
    req,
  );
}
