import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(
  req: Request,
  { params }: { params: { schoolId: string } },
) {
  return apiRequest(
    `/api/v1/schools/${params.schoolId}`,
    { method: "GET" },
    req,
  );
}

export async function PUT(
  req: Request,
  { params }: { params: { schoolId: string } },
) {
  return apiRequest(
    `/api/v1/schools/${params.schoolId}`,
    await proxyBodyInit(req, "PUT"),
    req,
  );
}

export async function DELETE(
  req: Request,
  { params }: { params: { schoolId: string } },
) {
  return apiRequest(
    `/api/v1/schools/${params.schoolId}`,
    { method: "DELETE" },
    req,
  );
}
