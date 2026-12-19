import type { DataTablePage } from "@/components/shared/data-table/types";

type Invite = {
  id: string;
  email: string;
  role: string;
  status: string;
  invited_by: string;
  expires_at: string;
  accepted_at?: string;
  created_at: string;
};

export type { Invite };

type ListInvitesParams = {
  cursor: string | null;
  limit: number;
  search?: string;
  sorting: { id: string; desc: boolean }[];
  filters: Record<string, unknown>;
};

export async function listInvites({
  cursor,
  limit,
  search,
  sorting,
  filters,
}: ListInvitesParams): Promise<DataTablePage<Invite>> {
  const params = new URLSearchParams();
  params.set("limit", String(limit));
  if (cursor) params.set("cursor", cursor);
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

  const res = await fetch(`/api/v1/school-invites?${params.toString()}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch invites");
  }

  const raw = await res.json();
  return {
    data: (raw.data ?? []).map((i: Invite) => ({
      id: i.id,
      email: i.email,
      role: i.role,
      status: i.status,
      invited_by: i.invited_by,
      expires_at: i.expires_at,
      accepted_at: i.accepted_at,
      created_at: i.created_at,
    })),
    nextCursor: raw.meta?.next_cursor ?? null,
    hasMore: !!raw.meta?.has_more,
  };
}
