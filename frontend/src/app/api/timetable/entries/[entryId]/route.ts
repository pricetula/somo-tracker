import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(
  req: Request,
  { params }: { params: Promise<{ entryId: string }> },
) {
  const { entryId } = await params;
  return apiRequest(`/api/v1/timetable/entries/${entryId}`, { method: "GET" }, req);
}

export async function PATCH(
  req: Request,
  { params }: { params: Promise<{ entryId: string }> },
) {
  const { entryId } = await params;
  return apiRequest(
    `/api/v1/timetable/entries/${entryId}`,
    await proxyBodyInit(req, "PATCH"),
    req,
  );
}

export async function DELETE(
  req: Request,
  { params }: { params: Promise<{ entryId: string }> },
) {
  const { entryId } = await params;
  return apiRequest(
    `/api/v1/timetable/entries/${entryId}`,
    { method: "DELETE" },
    req,
  );
}