import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(req: Request) {
  return apiRequest(
    "/api/v1/education/schools/config",
    { method: "GET" },
    req,
  );
}

export async function PUT(req: Request) {
  return apiRequest(
    "/api/v1/education/schools/config",
    await proxyBodyInit(req, "PUT"),
    req,
  );
}
