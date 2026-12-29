import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(
  req: Request,
  { params }: { params: Promise<{ yearId: string }> },
) {
  const { yearId } = await params;
  return apiRequest(
    `/api/v1/academic-years/${yearId}`,
    { method: "GET" },
    req,
  );
}

export async function PUT(
  req: Request,
  { params }: { params: Promise<{ yearId: string }> },
) {
  const { yearId } = await params;
  return apiRequest(
    `/api/v1/academic-years/${yearId}`,
    await proxyBodyInit(req, "PUT"),
    req,
  );
}

export async function PATCH(
  req: Request,
  { params }: { params: Promise<{ yearId: string }> },
) {
  const { yearId } = await params;
  return apiRequest(
    `/api/v1/academic-years/${yearId}`,
    await proxyBodyInit(req, "PATCH"),
    req,
  );
}
