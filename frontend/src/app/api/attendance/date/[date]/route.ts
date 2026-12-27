import { apiRequest } from "@/lib/api-client";

export const dynamic = "force-dynamic";

export async function GET(
  req: Request,
  { params }: { params: Promise<{ date: string }> },
) {
  const { date } = await params;
  return apiRequest(`/api/v1/attendance/${date}`, { method: "GET" }, req);
}