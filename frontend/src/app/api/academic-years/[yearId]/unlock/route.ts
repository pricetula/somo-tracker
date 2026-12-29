import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function PATCH(
  req: Request,
  { params }: { params: Promise<{ yearId: string }> },
) {
  const { yearId } = await params;
  return apiRequest(
    `/api/v1/academic-years/${yearId}/unlock`,
    await proxyBodyInit(req, "PATCH"),
    req,
  );
}
