import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function PATCH(
  req: Request,
  { params }: { params: Promise<{ termId: string }> },
) {
  const { termId } = await params;
  return apiRequest(
    `/api/v1/terms/${termId}/unlock`,
    await proxyBodyInit(req, "PATCH"),
    req,
  );
}
