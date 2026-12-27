import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function PATCH(
  req: Request,
  { params }: { params: Promise<{ periodId: string }> },
) {
  const { periodId } = await params;
  return apiRequest(
    `/api/v1/timetable/periods/${periodId}`,
    await proxyBodyInit(req, "PATCH"),
    req,
  );
}

export async function DELETE(
  req: Request,
  { params }: { params: Promise<{ periodId: string }> },
) {
  const { periodId } = await params;
  return apiRequest(
    `/api/v1/timetable/periods/${periodId}`,
    { method: "DELETE" },
    req,
  );
}