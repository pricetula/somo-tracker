import type {
  DataTablePage,
} from "@/components/shared/data-table/types";
import type {
  SystemSubject,
  SystemSubjectResponse,
  SystemSubjectListResponse,
  SchoolSubject,
  SchoolSubjectWithLevel,
  SchoolSubjectWithLevelResponse,
  SchoolSubjectResponse,
  SchoolSubjectInput,
  CreateSchoolSubjectInput,
  UpdateSchoolSubjectFlagsInput,
} from "../types/subjects";

/**
 * Transform backend system subject response to frontend type.
 */
function transformSystemSubject(
  s: SystemSubjectResponse,
): SystemSubject {
  return {
    id: s.id ?? "",
    code: s.code ?? "",
    name: s.name ?? "",
    isCompulsoryDefault: s.is_compulsory_default ?? false,
    levelName: s.level_name ?? "",
    levelSortOrder: s.level_sort_order ?? 0,
    createdAt: s.created_at ?? "",
  };
}

/**
 * Transform backend school subject with level response to frontend type.
 */
function transformSchoolSubjectWithLevel(
  s: SchoolSubjectWithLevelResponse,
): SchoolSubjectWithLevel {
  return {
    id: s.id ?? "",
    schoolId: s.school_id ?? "",
    educationLevelId: s.education_level_id ?? "",
    code: s.code ?? "",
    name: s.name ?? "",
    isCompulsory: s.is_compulsory ?? false,
    isActive: s.is_active ?? false,
    createdAt: s.created_at ?? "",
    levelName: s.level_name ?? "",
    levelSortOrder: s.level_sort_order ?? 0,
  };
}

/**
 * Transform backend school subject response to frontend type.
 */
function transformSchoolSubject(s: SchoolSubjectResponse): SchoolSubject {
  return {
    id: s.id ?? "",
    schoolId: s.school_id ?? "",
    educationLevelId: s.education_level_id ?? "",
    code: s.code ?? "",
    name: s.name ?? "",
    isCompulsory: s.is_compulsory ?? false,
    isActive: s.is_active ?? false,
    createdAt: s.created_at ?? "",
  };
}

/**
 * listSystemSubjects fetches all system-level subjects for an education system.
 */
export async function listSystemSubjects(
  educationSystemId: string,
): Promise<SystemSubject[]> {
  const res = await fetch(
    `/api/subjects?education_system_id=${encodeURIComponent(educationSystemId)}`,
    {
      method: "GET",
      credentials: "include",
    },
  );

  if (!res.ok) {
    throw new Error("Failed to fetch system subjects");
  }

  const raw = (await res.json()) as SystemSubjectListResponse;
  return (raw.subjects ?? []).map(transformSystemSubject);
}

type ListSchoolSubjectsParams = {
  cursor: string | null;
  limit: number;
  search?: string;
  sorting: { id: string; desc: boolean }[];
  filters?: Record<string, unknown>;
};

/**
 * listSchoolSubjects fetches a page of school subjects for the active school,
 * with support for search, filtering, and sorting.
 */
export async function listSchoolSubjects({
  cursor,
  limit,
  search,
  sorting,
  filters = {},
}: ListSchoolSubjectsParams): Promise<DataTablePage<SchoolSubjectWithLevel>> {
  const params = new URLSearchParams();
  params.set("limit", String(limit));
  if (cursor) params.set("offset", cursor);
  if (search) params.set("search", search);
  if (sorting.length) {
    params.set("sort", sorting[0].id);
    params.set("order", sorting[0].desc ? "desc" : "asc");
  }
  if (filters.levelName) {
    params.set("education_level_id", String(filters.levelName));
  }
  if (filters.isCompulsory) {
    params.set("is_compulsory", String(filters.isCompulsory));
  }
  if (filters.isActive !== undefined && filters.isActive !== null && filters.isActive !== "") {
    params.set("is_active", String(filters.isActive));
  }
  if (filters.code) {
    params.set("search", String(filters.code));
  }
  if (filters.name) {
    params.set("search", String(filters.name));
  }

  const res = await fetch(`/api/school-subjects?${params.toString()}`, {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch school subjects");
  }

  const raw = (await res.json()) as {
    subjects: SchoolSubjectWithLevelResponse[];
    limit: number;
    offset: number;
    next_cursor?: string;
    has_more: boolean;
  };
  return {
    data: raw.subjects.map(transformSchoolSubjectWithLevel),
    nextCursor: raw.next_cursor ?? null,
    hasMore: raw.has_more ?? false,
  };
}

/**
 * getSchoolSubject fetches a single school subject by ID.
 */
export async function getSchoolSubject(
  subjectId: string,
): Promise<SchoolSubjectWithLevel> {
  const res = await fetch(`/api/school-subjects/${encodeURIComponent(subjectId)}`, {
    method: "GET",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch school subject");
  }

  const raw = (await res.json()) as SchoolSubjectWithLevelResponse;
  return transformSchoolSubjectWithLevel(raw);
}

/**
 * createSchoolSubject creates a new school subject for the active school.
 */
export async function createSchoolSubject(
  input: CreateSchoolSubjectInput,
): Promise<SchoolSubject> {
  const payload: SchoolSubjectInput = {
    education_level_id: input.educationLevelId,
    code: input.code,
    name: input.name,
    is_compulsory: input.isCompulsory,
    is_active: input.isActive,
  };

  const res = await fetch("/api/school-subjects", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify(payload),
  });

  if (!res.ok) {
    throw new Error("Failed to create school subject");
  }

  const raw = (await res.json()) as SchoolSubjectResponse;
  return transformSchoolSubject(raw);
}

/**
 * updateSchoolSubjectFlags updates the compulsory/active flags of a school subject.
 */
export async function updateSchoolSubjectFlags(
  subjectId: string,
  input: UpdateSchoolSubjectFlagsInput,
): Promise<{ ok: boolean }> {
  const res = await fetch(
    `/api/school-subjects/${encodeURIComponent(subjectId)}`,
    {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      credentials: "include",
      body: JSON.stringify(input),
    },
  );

  if (!res.ok) {
    throw new Error("Failed to update school subject flags");
  }

  return res.json() as Promise<{ ok: boolean }>;
}