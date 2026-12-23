export type Viewer = {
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
  filters: Record<string, unknown>;
}

export async function listViewers({
  cursor,
  limit,
  search,
  sorting,
  filters,
}: ListParams): Promise<{ data: Viewer[]; nextCursor: string | null; hasMore: boolean }> {
  const params = new URLSearchParams();
  params.set("limit", String(limit));
  if (cursor) params.set("offset", cursor);
  if (search) params.set("search", search);
  if (sorting.length) {
    params.set("sort", sorting[0].id);
    params.set("order", sorting[0].desc ? "desc" : "asc");
  }

  const res = await fetch(`/api/viewers?${params.toString()}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch viewers");
  }

  const raw = await res.json();
  return {
    data: (raw.viewers ?? []).map((v: Viewer) => ({
      id: v.id,
      email: v.email,
      name: v.name,
      status: v.status,
      role: v.role,
      created_at: v.created_at,
      updated_at: v.updated_at,
    })),
    nextCursor: null,
    hasMore: false,
  };
}

export async function getViewer(id: string): Promise<Viewer> {
  const res = await fetch(`/api/viewers/${id}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch viewer");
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
