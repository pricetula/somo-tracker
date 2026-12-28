export type Owner = {
  id: string;
  email: string;
  name: string;
  status: string;
  role: string;
  created_at: string;
  updated_at: string;
};

interface ListParams {
  cursor: string | null;
  limit: number;
  search?: string;
  sorting: { id: string; desc: boolean }[];
  filters?: Record<string, unknown>;
}

export async function listOwners({
  cursor,
  limit,
  search,
  sorting,
  filters = {},
}: ListParams): Promise<{ data: Owner[]; nextCursor: string | null; hasMore: boolean }> {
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
  if (filters.role) {
    const value = filters.role;
    const values = Array.isArray(value) ? value : [value];
    for (const v of values) {
      if (v) params.append("role", String(v));
    }
  }

  const res = await fetch(`/api/owners?${params.toString()}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch owners");
  }

  const raw = await res.json();
  return {
    data: (raw.owners ?? []).map((o: Owner) => ({
      id: o.id,
      email: o.email,
      name: o.name,
      status: o.status,
      role: o.role,
      created_at: o.created_at,
      updated_at: o.updated_at,
    })),
    nextCursor: raw.next_cursor ?? null,
    hasMore: raw.has_more ?? false,
  };
}

export async function getOwner(id: string): Promise<Owner> {
  const res = await fetch(`/api/owners/${id}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch owner");
  }

  const raw = await res.json();
  return {
    id: raw.id,
    email: raw.email,
    name: raw.name,
    status: raw.status,
    role: raw.role,
    created_at: raw.created_at,
    updated_at: raw.updated_at,
  };
}
