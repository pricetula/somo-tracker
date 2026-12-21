import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function DELETE(
  req: Request,
  { params }: { params: Promise<{ id: string }> },
) {
  const { id } = await params;
  return apiRequest(
    `/api/v1/school-invites/${id}`,
    await proxyBodyInit(req, "DELETE"),
    req,
  );
}
