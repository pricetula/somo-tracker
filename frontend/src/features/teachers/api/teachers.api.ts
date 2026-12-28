type Teacher = {
  id: string;
  school_id: string;
  employee_number: string;
  full_name: string;
  created_at: string;
  updated_at: string;
};

export type { Teacher };

interface ListParams {
  cursor: string | null;
  limit: number;
  search?: string;
  sorting: { id: string; desc: boolean }[];
  filters?: Record<string, unknown>;
}

export async function listTeachers({
  cursor,
  limit,
  search,
  sorting,
  filters = {},
}: ListParams): Promise<{ data: Teacher[]; nextCursor: string | null; hasMore: boolean }> {
  const params = new URLSearchParams();
  params.set("limit", String(limit));
  if (cursor) {
    params.set("cursor", cursor);
  } else {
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

  const res = await fetch(`/api/teachers?${params.toString()}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch teachers");
  }

  const raw = await res.json();
  return {
    data: (raw.teachers ?? []).map((t: Teacher) => ({
      id: t.id,
      school_id: t.school_id,
      employee_number: t.employee_number,
      full_name: t.full_name,
      created_at: t.created_at,
      updated_at: t.updated_at,
    })),
    nextCursor: raw.next_cursor ?? null,
    hasMore: raw.has_more ?? false,
  };
}

export async function createTeacher(input: {
  employee_number: string;
  full_name: string;
}) {
  const res = await fetch("/api/teachers", {
    method: "POST",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });

  if (!res.ok) {
    throw new Error("Failed to create teacher");
  }

  return res.json();
}

export async function updateTeacher(
  id: string,
  input: {
    employee_number?: string;
    full_name?: string;
  },
) {
  const res = await fetch(`/api/teachers/${id}`, {
    method: "PATCH",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });

  if (!res.ok) {
    throw new Error("Failed to update teacher");
  }

  return res.json();
}

export async function deleteTeacher(id: string) {
  const res = await fetch(`/api/teachers/${id}`, {
    method: "DELETE",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to delete teacher");
  }

  return res.json();
}

export async function getTeacher(id: string): Promise<Teacher> {
  const res = await fetch(`/api/teachers/${id}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch teacher");
  }

  const raw = await res.json();
  return {
    id: raw.id,
    school_id: raw.school_id,
    employee_number: raw.employee_number,
    full_name: raw.full_name,
    created_at: raw.created_at,
    updated_at: raw.updated_at,
  };
}
