type Class = {
  id: string;
  school_id: string;
  grade_year_id: string;
  stream_id: string;
  class_name: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
};

type GradeYear = {
  id: string;
  school_id: string;
  education_level_id: string;
  grade_name: string;
  grade_number: number;
  is_active: boolean;
  created_at: string;
  updated_at: string;
};

type Stream = {
  id: string;
  school_id: string;
  name: string;
  sort_order: number;
  is_active: boolean;
  created_at: string;
  updated_at: string;
};

export type { Class, GradeYear, Stream };

interface ListParams {
  cursor: string | null;
  limit: number;
  search?: string;
  sorting: { id: string; desc: boolean }[];
  filters?: Record<string, unknown>;
}

export async function listGradeYears({
  cursor,
  limit,
  search,
  sorting,
  filters = {},
}: ListParams): Promise<{ data: GradeYear[]; nextCursor: string | null; hasMore: boolean }> {
  const params = new URLSearchParams();
  params.set("limit", String(limit));
  if (cursor) params.set("offset", cursor);
  if (search) params.set("search", search);
  if (sorting.length) {
    params.set("sort", sorting[0].id);
    params.set("order", sorting[0].desc ? "desc" : "asc");
  }

  const res = await fetch(`/api/grade-years?${params.toString()}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch grade years");
  }

  const raw = await res.json();
  return {
    data: (raw.grade_years ?? []).map((g: GradeYear) => ({
      id: g.id,
      school_id: g.school_id,
      education_level_id: g.education_level_id,
      grade_name: g.grade_name,
      grade_number: g.grade_number,
      is_active: g.is_active,
      created_at: g.created_at,
      updated_at: g.updated_at,
    })),
    nextCursor: null,
    hasMore: false,
  };
}

export async function createGradeYear(input: {
  education_level_id: string;
  grade_name: string;
  grade_number: number;
}) {
  const res = await fetch("/api/grade-years", {
    method: "POST",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });

  if (!res.ok) {
    throw new Error("Failed to create grade year");
  }

  return res.json();
}

export async function listStreams({
  cursor,
  limit,
  search,
  sorting,
  filters = {},
}: ListParams): Promise<{ data: Stream[]; nextCursor: string | null; hasMore: boolean }> {
  const params = new URLSearchParams();
  params.set("limit", String(limit));
  if (cursor) params.set("offset", cursor);
  if (search) params.set("search", search);
  if (sorting.length) {
    params.set("sort", sorting[0].id);
    params.set("order", sorting[0].desc ? "desc" : "asc");
  }

  const res = await fetch(`/api/streams?${params.toString()}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch streams");
  }

  const raw = await res.json();
  return {
    data: (raw.streams ?? []).map((s: Stream) => ({
      id: s.id,
      school_id: s.school_id,
      name: s.name,
      sort_order: s.sort_order,
      is_active: s.is_active,
      created_at: s.created_at,
      updated_at: s.updated_at,
    })),
    nextCursor: null,
    hasMore: false,
  };
}

export async function createStream(input: { name: string; sort_order?: number }) {
  const res = await fetch("/api/streams", {
    method: "POST",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({
      name: input.name,
      sort_order: input.sort_order ?? 0,
    }),
  });

  if (!res.ok) {
    throw new Error("Failed to create stream");
  }

  return res.json();
}

export async function listClasses({
  cursor,
  limit,
  search,
  sorting,
  filters = {},
}: ListParams): Promise<{ data: Class[]; nextCursor: string | null; hasMore: boolean }> {
  const params = new URLSearchParams();
  params.set("limit", String(limit));
  if (cursor) params.set("offset", cursor);
  if (search) params.set("search", search);
  if (sorting.length) {
    params.set("sort", sorting[0].id);
    params.set("order", sorting[0].desc ? "desc" : "asc");
  }
  if (filters.is_active !== undefined && filters.is_active !== null && filters.is_active !== "") {
    params.append("is_active", String(filters.is_active));
  }

  const res = await fetch(`/api/classes?${params.toString()}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch classes");
  }

  const raw = await res.json();
  return {
    data: (raw.classes ?? []).map((c: Class) => ({
      id: c.id,
      school_id: c.school_id,
      grade_year_id: c.grade_year_id,
      stream_id: c.stream_id,
      class_name: c.class_name,
      is_active: c.is_active,
      created_at: c.created_at,
      updated_at: c.updated_at,
    })),
    nextCursor: raw.next_cursor ?? null,
    hasMore: raw.has_more ?? false,
  };
}

export async function createClass(input: {
  grade_year_id: string;
  stream_id: string;
  class_name: string;
}) {
  const res = await fetch("/api/classes", {
    method: "POST",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });

  if (!res.ok) {
    throw new Error("Failed to create class");
  }

  return res.json();
}
