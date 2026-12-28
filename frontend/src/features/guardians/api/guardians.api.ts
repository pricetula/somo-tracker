type Guardian = {
  id: string;
  school_id: string;
  full_name: string;
  phone: string;
  email?: string;
  relationship: string;
  address?: string;
  is_emergency_contact: boolean;
  created_at: string;
  updated_at: string;
};

type StudentGuardian = {
  id: string;
  student_id: string;
  guardian_id: string;
  is_primary: boolean;
  created_at: string;
  updated_at: string;
};

export type { Guardian, StudentGuardian };

interface ListParams {
  cursor: string | null;
  limit: number;
  search?: string;
  sorting: { id: string; desc: boolean }[];
  filters?: Record<string, unknown>;
}

export async function listGuardians({
  cursor,
  limit,
  search,
  sorting,
  filters = {},
}: ListParams): Promise<{ data: Guardian[]; nextCursor: string | null; hasMore: boolean }> {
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
  if (filters.relationship) {
    const value = filters.relationship;
    const values = Array.isArray(value) ? value : [value];
    for (const v of values) {
      if (v) params.append("relationship", String(v));
    }
  }
  if (filters.is_emergency_contact !== undefined && filters.is_emergency_contact !== null && filters.is_emergency_contact !== "") {
    params.append("is_emergency_contact", String(filters.is_emergency_contact));
  }

  const res = await fetch(`/api/guardians?${params.toString()}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch guardians");
  }

  const raw = await res.json();
  return {
    data: (raw.guardians ?? []).map((g: Guardian) => ({
      id: g.id,
      school_id: g.school_id,
      full_name: g.full_name,
      phone: g.phone,
      email: g.email,
      relationship: g.relationship,
      address: g.address,
      is_emergency_contact: g.is_emergency_contact,
      created_at: g.created_at,
      updated_at: g.updated_at,
    })),
    nextCursor: raw.next_cursor ?? null,
    hasMore: raw.has_more ?? false,
  };
}

export async function createGuardian(input: {
  full_name: string;
  phone: string;
  email?: string;
  relationship: string;
  address?: string;
  is_emergency_contact?: boolean;
}) {
  const res = await fetch("/api/guardians", {
    method: "POST",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });

  if (!res.ok) {
    throw new Error("Failed to create guardian");
  }

  return res.json();
}

export async function updateGuardian(
  id: string,
  input: {
    full_name?: string;
    phone?: string;
    email?: string;
    relationship?: string;
    address?: string;
    is_emergency_contact?: boolean;
  },
) {
  const res = await fetch(`/api/guardians/${id}`, {
    method: "PATCH",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });

  if (!res.ok) {
    throw new Error("Failed to update guardian");
  }

  return res.json();
}

export async function deleteGuardian(id: string) {
  const res = await fetch(`/api/guardians/${id}`, {
    method: "DELETE",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to delete guardian");
  }

  return res.json();
}

export async function linkStudentGuardian(input: {
  student_id: string;
  guardian_id: string;
  is_primary?: boolean;
}) {
  const res = await fetch("/api/student-guardians", {
    method: "POST",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });

  if (!res.ok) {
    throw new Error("Failed to link student to guardian");
  }

  return res.json();
}

export async function unlinkStudentGuardian(id: string) {
  const res = await fetch(`/api/student-guardians/${id}`, {
    method: "DELETE",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to unlink student from guardian");
  }

  return res.json();
}

export async function getGuardian(id: string): Promise<Guardian> {
  const res = await fetch(`/api/guardians/${id}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch guardian");
  }

  const raw = await res.json();
  return {
    id: raw.id,
    school_id: raw.school_id,
    full_name: raw.full_name,
    phone: raw.phone,
    email: raw.email,
    relationship: raw.relationship,
    address: raw.address,
    is_emergency_contact: raw.is_emergency_contact,
    created_at: raw.created_at,
    updated_at: raw.updated_at,
  };
}
