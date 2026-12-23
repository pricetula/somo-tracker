import { apiRequest } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(
  req: Request,
  { params }: { params: Promise<{ teacherId: string }> },
) {
  const { teacherId } = await params;
  return apiRequest(`/api/v1/timetable/teachers/${teacherId}/weekly`, { method: "GET" }, req);
}