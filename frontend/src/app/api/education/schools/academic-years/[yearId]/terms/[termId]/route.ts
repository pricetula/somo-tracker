import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function PUT(
  req: Request,
  { params }: { params: Promise<{ termId: string }> },
) {
  const { termId } = await params;

  return apiRequest(
    `/api/v1/terms/${encodeURIComponent(termId)}`,
    await proxyBodyInit(req, "PUT"),
    req,
  );
}
