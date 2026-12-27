import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(
  req: Request,
  { params }: { params: Promise<{ id: string }> },
) {
  const { id } = await params;
  return apiRequest(`/api/v1/assessments/${id}`, { method: "GET" }, req);
}

export async function PATCH(
  req: Request,
  { params }: { params: Promise<{ id: string }> },
) {
  const { id } = await params;
  return apiRequest(
    `/api/v1/assessments/${id}`,
    await proxyBodyInit(req, "PATCH"),
    req,
  );
}

export async function DELETE(
  req: Request,
  { params }: { params: Promise<{ id: string }> },
) {
  const { id } = await params;
  return apiRequest(
    `/api/v1/assessments/${id}`,
    { method: "DELETE" },
    req,
  );
}
