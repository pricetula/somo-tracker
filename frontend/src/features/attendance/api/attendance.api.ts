import type { components } from "@/lib/generated/api";

export type Attendance =
  components["schemas"]["service.AttendanceResponse"];
export type AttendanceListResponse =
  components["schemas"]["service.AttendanceListResponse"];
export type RecordAttendanceRequest =
  components["schemas"]["service.RecordAttendanceRequest"];
export type UpdateAttendanceRequest =
  components["schemas"]["service.UpdateAttendanceRequest"];

interface ListAttendanceParams {
  class_id?: string;
  student_id?: string;
  attendance_date?: string;
  start_date?: string;
  end_date?: string;
  academic_year_id?: string;
  limit?: number;
  offset?: number;
}

export async function listAttendance(params: ListAttendanceParams = {}): Promise<AttendanceListResponse> {
  const searchParams = new URLSearchParams();
  if (params.class_id) searchParams.set("class_id", params.class_id);
  if (params.student_id) searchParams.set("student_id", params.student_id);
  if (params.attendance_date) searchParams.set("attendance_date", params.attendance_date);
  if (params.start_date) searchParams.set("start_date", params.start_date);
  if (params.end_date) searchParams.set("end_date", params.end_date);
  if (params.academic_year_id) searchParams.set("academic_year_id", params.academic_year_id);
  if (params.limit) searchParams.set("limit", String(params.limit));
  if (params.offset) searchParams.set("offset", String(params.offset));

  const res = await fetch(`/api/v1/attendance?${searchParams.toString()}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch attendance");
  }

  return res.json();
}

export async function recordAttendance(input: RecordAttendanceRequest): Promise<Attendance> {
  const res = await fetch("/api/v1/attendance", {
    method: "POST",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });

  if (!res.ok) {
    throw new Error("Failed to record attendance");
  }

  return res.json();
}

export async function updateAttendance(
  id: string,
  input: UpdateAttendanceRequest,
): Promise<Attendance> {
  const res = await fetch(`/api/v1/attendance/${id}`, {
    method: "PATCH",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });

  if (!res.ok) {
    throw new Error("Failed to update attendance");
  }

  return res.json();
}
