import type { DataTablePage } from "@/components/shared/data-table/types";

export type AcademicYear = {
  id: string;
  school_id: string;
  year_label: string;
  start_date: string;
  end_date: string;
  is_active: boolean;
  is_locked: boolean;
  created_at: string;
  updated_at: string;
};

interface ListAcademicYearsParams {
  cursor: string | null;
  limit: number;
  search?: string;
  sorting: { id: string; desc: boolean }[];
  filters?: Record<string, unknown>;
}

export async function listAcademicYears({
  cursor,
  limit,
  search,
  sorting,
  filters = {},
}: ListAcademicYearsParams): Promise<DataTablePage<AcademicYear>> {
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

  const res = await fetch(`/api/academic-years?${params.toString()}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch academic years");
  }

  const raw = await res.json();
  return {
    data: (raw.academic_years ?? []).map((y: AcademicYear) => ({
      id: y.id,
      school_id: y.school_id,
      year_label: y.year_label,
      start_date: y.start_date,
      end_date: y.end_date,
      is_active: y.is_active,
      is_locked: y.is_locked,
      created_at: y.created_at,
      updated_at: y.updated_at,
    })),
    nextCursor: raw.next_cursor ?? null,
    hasMore: raw.has_more ?? false,
  };
}

export async function getAcademicYear(id: string): Promise<AcademicYear> {
  const res = await fetch(`/api/academic-years/${id}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch academic year");
  }

  const raw = await res.json();
  return {
    id: raw.id,
    school_id: raw.school_id,
    year_label: raw.year_label,
    start_date: raw.start_date,
    end_date: raw.end_date,
    is_active: raw.is_active,
    is_locked: raw.is_locked,
    created_at: raw.created_at,
    updated_at: raw.updated_at,
  };
}

export async function getActiveAcademicYear(): Promise<AcademicYear | null> {
  const res = await fetch(`/api/academic-years/active`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    if (res.status === 404) {
      return null;
    }
    throw new Error("Failed to fetch active academic year");
  }

  const raw = await res.json();
  return {
    id: raw.id,
    school_id: raw.school_id,
    year_label: raw.year_label,
    start_date: raw.start_date,
    end_date: raw.end_date,
    is_active: raw.is_active,
    is_locked: raw.is_locked,
    created_at: raw.created_at,
    updated_at: raw.updated_at,
  };
}

export async function createAcademicYear(input: {
  year_label: string;
  start_date: string;
  end_date: string;
  is_active?: boolean;
  is_locked?: boolean;
}) {
  const res = await fetch("/api/academic-years", {
    method: "POST",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });

  if (!res.ok) {
    throw new Error("Failed to create academic year");
  }

  return res.json();
}

export async function updateAcademicYear(
  id: string,
  input: {
    year_label?: string;
    start_date?: string;
    end_date?: string;
    is_active?: boolean;
    is_locked?: boolean;
  },
) {
  const res = await fetch(`/api/academic-years/${id}`, {
    method: "PUT",
    credentials: "include",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });

  if (!res.ok) {
    throw new Error("Failed to update academic year");
  }

  return res.json();
}

export async function lockAcademicYear(id: string) {
  const res = await fetch(`/api/academic-years/${id}/lock`, {
    method: "PATCH",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to lock academic year");
  }

  return res.json();
}

export async function unlockAcademicYear(id: string) {
  const res = await fetch(`/api/academic-years/${id}/unlock`, {
    method: "PATCH",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to unlock academic year");
  }

  return res.json();
}
