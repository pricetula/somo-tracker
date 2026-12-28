import type { DataTablePage } from "@/components/shared/data-table/types";
import type { School, SchoolListResponse, SchoolResponse } from "../types/schools";
import { mapSchool } from "../types/schools";

type ListSchoolsPageParams = {
  cursor: string | null;
  limit: number;
  search?: string;
  sorting: { id: string; desc: boolean }[];
  filters?: Record<string, unknown>;
};

export async function listSchools(): Promise<School[]> {
  const res = await fetch("/api/schools", {
    method: "GET",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch schools");
  }

  const raw = (await res.json()) as SchoolListResponse;
  return (raw.schools ?? []).map(mapSchool);
}

export async function listSchoolsPage(
  params: ListSchoolsPageParams,
): Promise<DataTablePage<School>> {
  // The schools endpoint returns all schools in one page, so the table is
  // fed the full set and pagination is disabled (hasMore: false).
  const schools = await listSchools();
  return {
    data: schools,
    nextCursor: null,
    hasMore: false,
  };
}

export async function createSchool(
  input: { name: string; countryId?: string; educationSystemId?: string },
): Promise<void> {
  const res = await fetch("/api/schools", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify({
      name: input.name,
      country_id: input.countryId,
      education_system_id: input.educationSystemId,
    }),
  });

  if (!res.ok) {
    throw new Error("Failed to create school");
  }
}

export async function deleteSchool(schoolId: string): Promise<void> {
  const res = await fetch(`/api/schools/${schoolId}`, {
    method: "DELETE",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to delete school");
  }
}

export async function setActiveSchool(schoolId: string): Promise<void> {
  const res = await fetch("/api/schools/active", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify({
      school_id: schoolId,
    }),
  });

  if (!res.ok) {
    throw new Error("Failed to set active school");
  }
}
