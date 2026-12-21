import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function POST(
  req: Request,
  { params }: { params: Promise<{ id: string }> },
) {
  const { id } = await params;
  return apiRequest(
    `/api/v1/school-invites/${id}/resend`,
    await proxyBodyInit(req, "POST"),
    req,
  );
}
