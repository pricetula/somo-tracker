import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(req: Request, { params }: { params: { id: string } }) {
  return apiRequest(`/api/v1/viewers/${params.id}`, { method: "GET" }, req);
}

export async function PATCH(req: Request, { params }: { params: { id: string } }) {
  return apiRequest(
    `/api/v1/viewers/${params.id}`,
    await proxyBodyInit(req, "PATCH"),
    req,
  );
}

export async function DELETE(req: Request, { params }: { params: { id: string } }) {
  return apiRequest(`/api/v1/viewers/${params.id}`, { method: "DELETE" }, req);
}
