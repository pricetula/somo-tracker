import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function DELETE(req: Request, { params }: { params: { id: string } }) {
  return apiRequest(
    `/api/v1/school-invites/${params.id}`,
    await proxyBodyInit(req, "DELETE"),
    req,
  );
}
