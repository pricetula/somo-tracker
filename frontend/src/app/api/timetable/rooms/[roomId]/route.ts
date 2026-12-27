import { apiRequest, proxyBodyInit } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function PATCH(
  req: Request,
  { params }: { params: Promise<{ roomId: string }> },
) {
  const { roomId } = await params;
  return apiRequest(
    `/api/v1/timetable/rooms/${roomId}`,
    await proxyBodyInit(req, "PATCH"),
    req,
  );
}

export async function DELETE(
  req: Request,
  { params }: { params: Promise<{ roomId: string }> },
) {
  const { roomId } = await params;
  return apiRequest(
    `/api/v1/timetable/rooms/${roomId}`,
    { method: "DELETE" },
    req,
  );
}