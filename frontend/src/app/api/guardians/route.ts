import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(req: Request) {
  return apiRequest("/api/v1/guardians", { method: "GET" }, req);
}

export async function POST(req: Request) {
  return apiRequest(
    "/api/v1/guardians",
    await proxyBodyInit(req, "POST"),
    req,
  );
}
