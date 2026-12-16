import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(
  req: Request,
  { params }: { params: Promise<{ schoolId: string }> },
) {
  const { schoolId } = await params;
  return apiRequest(
    `/api/v1/schools/${schoolId}`,
    { method: "GET" },
    req,
  );
}

export async function PUT(
  req: Request,
  { params }: { params: Promise<{ schoolId: string }> },
) {
  const { schoolId } = await params;
  return apiRequest(
    `/api/v1/schools/${schoolId}`,
    await proxyBodyInit(req, "PUT"),
    req,
  );
}

export async function DELETE(
  req: Request,
  { params }: { params: Promise<{ schoolId: string }> },
) {
  const { schoolId } = await params;
  return apiRequest(
    `/api/v1/schools/${schoolId}`,
    { method: "DELETE" },
    req,
  );
}
