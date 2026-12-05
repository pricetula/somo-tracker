import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(req: Request) {
  return apiRequest(
    "/api/v1/education/schools/subjects",
    { method: "GET" },
    req,
  );
}

export async function PUT(req: Request) {
  return apiRequest(
    "/api/v1/education/schools/subjects",
    await proxyBodyInit(req, "PUT"),
    req,
  );
}
