export type Parent = {
  id: string;
  full_name: string;
  email: string;
  phone: string;
  relationship: string;
  status: string;
  created_at: string;
  updated_at: string;
};

interface ListParams {
  cursor: string | null;
  limit: number;
  search?: string;
  sorting: { id: string; desc: boolean }[];
  filters: Record<string, unknown>;
}

export async function listParents({
  cursor,
  limit,
  search,
  sorting,
  filters,
}: ListParams): Promise<{ data: Parent[]; nextCursor: string | null; hasMore: boolean }> {
  const params = new URLSearchParams();
  params.set("limit", String(limit));
  if (cursor) params.set("offset", cursor);
  if (search) params.set("search", search);
  if (sorting.length) {
    params.set("sort", sorting[0].id);
    params.set("order", sorting[0].desc ? "desc" : "asc");
  }

  const res = await fetch(`/api/parents?${params.toString()}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch parents");
  }

  const raw = await res.json();
  return {
    data: (raw.parents ?? []).map((p: Parent) => ({
      id: p.id,
      full_name: p.full_name,
      email: p.email,
      phone: p.phone,
      relationship: p.relationship,
      status: p.status,
      created_at: p.created_at,
      updated_at: p.updated_at,
    })),
    nextCursor: null,
    hasMore: false,
  };
}

export async function getParent(id: string): Promise<Parent> {
  const res = await fetch(`/api/parents/${id}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch parent");
  }

  const raw = await res.json();
  return {
    id: raw.id,
    full_name: raw.full_name,
    email: raw.email,
    phone: raw.phone,
    relationship: raw.relationship,
    status: raw.status,
    created_at: raw.created_at,
    updated_at: raw.updated_at,
  };
}
