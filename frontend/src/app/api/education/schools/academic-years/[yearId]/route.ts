import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function PUT(
  req: Request,
  { params }: { params: Promise<{ yearId: string }> },
) {
  const { yearId } = await params;

  return apiRequest(
    `/api/v1/education/schools/academic-years/${encodeURIComponent(yearId)}`,
    await proxyBodyInit(req, "PUT"),
    req,
  );
}
