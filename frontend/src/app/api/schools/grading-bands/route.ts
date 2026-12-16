import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function PUT(req: Request) {
  return apiRequest(
    "/api/v1/schools/grading-bands",
    await proxyBodyInit(req, "PUT"),
    req,
  );
}
