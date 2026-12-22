import { apiRequest } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(
  req: Request,
  { params }: { params: Promise<{ id: string }> },
) {
  const { id } = await params;
  return apiRequest(`/api/v1/attendance/student/${id}`, { method: "GET" }, req);
}
