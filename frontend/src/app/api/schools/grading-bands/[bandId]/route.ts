import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function PATCH(
  req: Request,
  { params }: { params: Promise<{ bandId: string }> },
) {
  const { bandId } = await params;
  return apiRequest(
    `/api/v1/schools/grading-bands/${bandId}`,
    await proxyBodyInit(req, "PATCH"),
    req,
  );
}