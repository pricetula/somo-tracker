import type { DataTablePage } from "@/components/shared/data-table/types";

type Invite = {
  id: string;
  email: string;
  first_name: string;
  last_name: string;
  role: string;
  status: string;
  invited_by: string;
  invited_by_name: string;
  expires_at: string;
  accepted_at?: string;
  created_at: string;
};

export type { Invite };

type CreateInviteInput = {
  email: string;
  first_name?: string;
  last_name?: string;
  role: "guardian" | "teacher" | "admin" | "owner";
};

export type { CreateInviteInput };

type AcceptInviteInput = {
  token: string;
};

export type { AcceptInviteInput };

type AcceptInviteResponse = {
  school_id: string;
  role: string;
};

export type { AcceptInviteResponse };

export async function createInvite(input: CreateInviteInput): Promise<Invite> {
  const res = await fetch(`/api/school-invites`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify({
      email: input.email,
      first_name: input.first_name,
      last_name: input.last_name,
      role: input.role,
    }),
  });

  if (!res.ok) {
    throw new Error("Failed to create invite");
  }

  const raw = await res.json();
  return {
    id: raw.id ?? "",
    email: raw.email ?? "",
    first_name: raw.first_name ?? "",
    last_name: raw.last_name ?? "",
    role: raw.role ?? "",
    status: raw.status ?? "",
    invited_by: raw.invited_by ?? "",
    invited_by_name: raw.invited_by_name ?? "",
    expires_at: raw.expires_at ?? "",
    accepted_at: raw.accepted_at ?? undefined,
    created_at: raw.created_at ?? "",
  };
}

export async function acceptInvite(input: AcceptInviteInput): Promise<AcceptInviteResponse> {
  const res = await fetch(`/api/school-invites/accept`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify({
      token: input.token,
    }),
  });

  if (!res.ok) {
    throw new Error("Failed to accept invite");
  }

  const raw = await res.json();
  return {
    school_id: raw.school_id ?? "",
    role: raw.role ?? "",
  };
}

type ListInvitesParams = {
  cursor: string | null;
  limit: number;
  search?: string;
  sorting: { id: string; desc: boolean }[];
  filters?: Record<string, unknown>;
};

export async function listInvites({
  cursor,
  limit,
  search,
  sorting,
  filters = {},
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

  const res = await fetch(`/api/school-invites?${params.toString()}`, {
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
      first_name: i.first_name,
      last_name: i.last_name,
      role: i.role,
      status: i.status,
      invited_by: i.invited_by,
      invited_by_name: i.invited_by_name,
      expires_at: i.expires_at,
      accepted_at: i.accepted_at,
      created_at: i.created_at,
    })),
    nextCursor: raw.meta?.next_cursor ?? null,
    hasMore: !!raw.meta?.has_more,
  };
}
