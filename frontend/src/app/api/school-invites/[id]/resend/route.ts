import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function POST(req: Request, { params }: { params: { id: string } }) {
  return apiRequest(
    `/api/v1/school-invites/${params.id}/resend`,
    await proxyBodyInit(req, "POST"),
    req,
  );
}
