import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(req: Request) {
  return apiRequest("/api/v1/timetable/periods", { method: "GET" }, req);
}

export async function POST(req: Request) {
  return apiRequest(
    "/api/v1/timetable/periods",
    await proxyBodyInit(req, "POST"),
    req,
  );
}