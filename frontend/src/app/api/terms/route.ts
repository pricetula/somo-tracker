import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(
  req: Request,
  { params }: { params: Promise<{}> },
) {
  const { searchParams } = new URL(req.url);
  const yearId = searchParams.get("yearId") ?? "";

  return apiRequest(
    `/api/v1/terms?yearId=${encodeURIComponent(yearId)}`,
    { method: "GET" },
    req,
  );
}

export async function POST(
  req: Request,
) {
  return apiRequest(
    `/api/v1/terms`,
    await proxyBodyInit(req, "POST"),
    req,
  );
}
