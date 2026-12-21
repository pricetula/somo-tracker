import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(req: Request) {
  return apiRequest(
    `/api/v1/school-invites${new URL(req.url).search}`,
    { method: "GET" },
    req,
  );
}

export async function POST(req: Request) {
  return apiRequest(
    "/api/v1/school-invites",
    await proxyBodyInit(req, "POST"),
    req,
  );
}
