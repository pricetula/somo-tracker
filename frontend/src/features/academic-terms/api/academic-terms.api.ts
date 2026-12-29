import type { DataTablePage } from "@/components/shared/data-table/types";

export type AcademicTerm = {
  id: string;
  school_id: string;
  academic_year_id: string;
  term_name: string;
  start_date: string;
  end_date: string;
  sort_order: number;
  is_active: boolean;
  is_locked: boolean;
  created_at: string;
};

interface ListAcademicTermsParams {
  yearId: string;
  cursor: string | null;
  limit: number;
  search?: string;
  sorting: { id: string; desc: boolean }[];
  filters?: Record<string, unknown>;
}

export async function listAcademicTerms({
  yearId,
  cursor,
  limit,
  search,
  sorting,
  filters = {},
}: ListAcademicTermsParams): Promise<DataTablePage<AcademicTerm>> {
  const params = new URLSearchParams();
  params.set("yearId", yearId);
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

  const res = await fetch(`/api/terms?${params.toString()}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch academic terms");
  }

  const raw = await res.json();
  return {
    data: (raw.academic_terms ?? []).map((t: AcademicTerm) => ({
      id: t.id,
      school_id: t.school_id,
      academic_year_id: t.academic_year_id,
      term_name: t.term_name,
      start_date: t.start_date,
      end_date: t.end_date,
      sort_order: t.sort_order,
      is_active: t.is_active,
      is_locked: t.is_locked,
      created_at: t.created_at,
    })),
    nextCursor: raw.next_cursor ?? null,
    hasMore: raw.has_more ?? false,
  };
}

export async function getAcademicTerm(id: string): Promise<AcademicTerm> {
  const res = await fetch(`/api/terms/${id}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch academic term");
  }

  const raw = await res.json();
  return {
    id: raw.id,
    school_id: raw.school_id,
    academic_year_id: raw.academic_year_id,
    term_name: raw.term_name,
    start_date: raw.start_date,
    end_date: raw.end_date,
    sort_order: raw.sort_order,
    is_active: raw.is_active,
    is_locked: raw.is_locked,
    created_at: raw.created_at,
  };
}

export async function getActiveAcademicTerm(yearId: string): Promise<AcademicTerm | null> {
  const res = await fetch(`/api/terms/current?yearId=${encodeURIComponent(yearId)}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    if (res.status === 404) {
      return null;
    }
    throw new Error("Failed to fetch active academic term");
  }

  const raw = await res.json();
  return {
    id: raw.id,
    school_id: raw.school_id,
    academic_year_id: raw.academic_year_id,
    term_name: raw.term_name,
    start_date: raw.start_date,
    end_date: raw.end_date,
    sort_order: raw.sort_order,
    is_active: raw.is_active,
    is_locked: raw.is_locked,
    created_at: raw.created_at,
  };
}

export async function createAcademicTerm(input: {
  year_id: string;
  term_name: string;
  start_date: string;
  end_date: string;
  sort_order: number;
  is_active?: boolean;
  is_locked?: boolean;
}) {
  const res = await fetch("/api/terms", {
    method: "POST",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });

  if (!res.ok) {
    throw new Error("Failed to create academic term");
  }

  return res.json();
}

export async function updateAcademicTerm(
  id: string,
  input: {
    year_id?: string;
    term_name?: string;
    start_date?: string;
    end_date?: string;
    sort_order?: number;
    is_active?: boolean;
    is_locked?: boolean;
  },
) {
  const res = await fetch(`/api/terms/${id}`, {
    method: "PUT",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });

  if (!res.ok) {
    throw new Error("Failed to update academic term");
  }

  return res.json();
}

export async function lockAcademicTerm(id: string) {
  const res = await fetch(`/api/terms/${id}/lock`, {
    method: "PATCH",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to lock academic term");
  }

  return res.json();
}

export async function unlockAcademicTerm(id: string) {
  const res = await fetch(`/api/terms/${id}/unlock`, {
    method: "PATCH",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to unlock academic term");
  }

  return res.json();
}
