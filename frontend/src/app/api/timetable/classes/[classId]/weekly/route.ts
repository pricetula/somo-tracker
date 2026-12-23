import { apiRequest } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(
  req: Request,
  { params }: { params: Promise<{ classId: string }> },
) {
  const { classId } = await params;
  return apiRequest(`/api/v1/timetable/classes/${classId}/weekly`, { method: "GET" }, req);
}