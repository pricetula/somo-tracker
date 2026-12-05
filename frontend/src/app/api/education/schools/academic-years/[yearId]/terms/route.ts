import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(
  req: Request,
  { params }: { params: Promise<{ yearId: string }> },
) {
  const { yearId } = await params;

  return apiRequest(
    `/api/v1/education/schools/academic-years/${encodeURIComponent(yearId)}/terms`,
    { method: "GET" },
    req,
  );
}

export async function POST(
  req: Request,
  { params }: { params: Promise<{ yearId: string }> },
) {
  const { yearId } = await params;

  return apiRequest(
    `/api/v1/education/schools/academic-years/${encodeURIComponent(yearId)}/terms`,
    await proxyBodyInit(req, "POST"),
    req,
  );
}
