import type { DataTablePage } from "@/components/shared/data-table/types";

type Student = {
  id: string;
  admission_number: string;
  full_name: string;
  status: string;
  date_of_birth?: string;
  created_at: string;
  updated_at: string;
};

export type { Student };

interface ListStudentsParams {
  cursor: string | null;
  limit: number;
  search?: string;
  sorting: { id: string; desc: boolean }[];
  filters?: Record<string, unknown>;
}

export async function listStudents({
  cursor,
  limit,
  search,
  sorting,
  filters = {},
}: ListStudentsParams): Promise<DataTablePage<Student>> {
  const params = new URLSearchParams();
  params.set("limit", String(limit));
  if (cursor) {
    // Cursor-based pagination: pass the opaque cursor string from the backend.
    params.set("cursor", cursor);
  } else {
    // First page or no cursor: offset defaults to 0 on the backend.
    params.set("offset", "0");
  }
  if (search) params.set("search", search);
  if (sorting.length) {
    params.set("sort", sorting[0].id);
    params.set("order", sorting[0].desc ? "desc" : "asc");
  }
  if (filters.status) {
    const value = filters.status;
    const values = Array.isArray(value) ? value : [value];
    for (const v of values) {
      if (v) params.append("status", String(v));
    }
  }

  const res = await fetch(`/api/students?${params.toString()}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch students");
  }

  const raw = await res.json();
  return {
    data: (raw.students ?? []).map((s: Student) => ({
      id: s.id,
      admission_number: s.admission_number,
      full_name: s.full_name,
      status: s.status,
      date_of_birth: s.date_of_birth,
      created_at: s.created_at,
      updated_at: s.updated_at,
    })),
    nextCursor: raw.next_cursor ?? null,
    hasMore: raw.has_more ?? false,
  };
}

export async function createStudent(input: {
  admission_number: string;
  full_name: string;
  date_of_birth?: string;
}) {
  const res = await fetch("/api/students", {
    method: "POST",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });

  if (!res.ok) {
    throw new Error("Failed to create student");
  }

  return res.json();
}

export async function deleteStudents(ids: string[]) {
  const res = await fetch("/api/students/bulk-delete", {
    method: "POST",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({ student_ids: ids }),
  });

  if (!res.ok) {
    throw new Error("Failed to delete students");
  }

  const raw = await res.json();
  return {
    deletedIds: raw.deleted_ids ?? [],
    failed: (raw.failed ?? []).map((f: { id: string; code?: string; message: string }) => ({
      id: f.id,
      code: f.code,
      message: f.message,
    })),
  };
}

export async function enrollStudents({
  studentIds,
  classId,
  academicYearId,
}: {
  studentIds: string[];
  classId: string;
  academicYearId: string;
}) {
  const res = await fetch("/api/students/enroll", {
    method: "POST",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({
      student_ids: studentIds,
      class_id: classId,
      academic_year_id: academicYearId,
    }),
  });

  if (!res.ok) {
    throw new Error("Failed to enroll students");
  }

  const raw = await res.json();
  return {
    enrolledIds: raw.enrolled_ids ?? [],
    failed: (raw.failed ?? []).map((f: { id: string; code?: string; message: string }) => ({
      id: f.id,
      code: f.code,
      message: f.message,
    })),
  };
}
