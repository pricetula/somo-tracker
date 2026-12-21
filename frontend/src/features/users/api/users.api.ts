import type { DataTablePage } from "@/components/shared/data-table/types";
import type { User, UserRole, UserStatus } from "../types";

interface ListUsersParams {
  cursor: string | null;
  limit: number;
  search?: string;
  status?: UserStatus | UserStatus[];
  role?: UserRole | UserRole[];
}

export async function listUsers({
  cursor,
  limit,
  search,
  status,
  role,
}: ListUsersParams): Promise<DataTablePage<User>> {
  const params = new URLSearchParams();
  params.set("limit", String(limit));
  if (cursor) params.set("cursor", cursor);
  if (search) params.set("search", search);
  if (status) {
    const values = Array.isArray(status) ? status : [status];
    for (const v of values) {
      if (v) params.append("status", String(v));
    }
  }
  if (role) {
    const values = Array.isArray(role) ? role : [role];
    for (const v of values) {
      if (v) params.append("role", String(v));
    }
  }

  const res = await fetch(`/api/users?${params.toString()}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch users");
  }

  const raw = await res.json();
  return {
    data: (raw.users ?? []).map((u: User) => ({
      id: u.id,
      email: u.email,
      name: u.name,
      status: u.status,
      role: u.role,
      created_at: u.created_at,
      email_verified: u.email_verified,
    })),
    nextCursor: raw.next_cursor ?? null,
    hasMore: raw.has_more ?? false,
  };
}
