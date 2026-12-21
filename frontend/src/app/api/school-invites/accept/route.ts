import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function POST(req: Request) {
  return apiRequest(
    "/api/v1/school-invites/accept",
    await proxyBodyInit(req, "POST"),
    req,
  );
}
