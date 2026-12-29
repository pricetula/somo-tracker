import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(
  req: Request,
  { params }: { params: Promise<{ termId: string }> },
) {
  const { termId } = await params;
  return apiRequest(`/api/v1/terms/${termId}`, { method: "GET" }, req);
}

export async function PUT(
  req: Request,
  { params }: { params: Promise<{ termId: string }> },
) {
  const { termId } = await params;
  return apiRequest(
    `/api/v1/terms/${termId}`,
    await proxyBodyInit(req, "PUT"),
    req,
  );
}

export async function PATCH(
  req: Request,
  { params }: { params: Promise<{ termId: string }> },
) {
  const { termId } = await params;
  return apiRequest(
    `/api/v1/terms/${termId}`,
    await proxyBodyInit(req, "PATCH"),
    req,
  );
}
