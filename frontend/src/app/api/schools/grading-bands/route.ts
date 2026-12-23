import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(req: Request) {
  return apiRequest(
    "/api/v1/schools/grading-bands",
    { method: "GET" },
    req,
  );
}

export async function POST(req: Request) {
  return apiRequest(
    "/api/v1/schools/grading-bands",
    await proxyBodyInit(req, "POST"),
    req,
  );
}

export async function PUT(req: Request) {
  return apiRequest(
    "/api/v1/schools/grading-bands",
    await proxyBodyInit(req, "PUT"),
    req,
  );
}
