import type { DataTablePage } from "@/components/shared/data-table/types";
import type {
  AcademicTermInput,
  AcademicYearInput,
  GradingBandInput,
  SchoolSubjectInput,
  School,
  SchoolConfigResponse,
  SchoolListResponse,
  SchoolResponse,
  SchoolSubject,
  AcademicYear,
  AcademicTerm,
} from "../types/schools";
import {
  mapSchool,
  mapGradingBand,
  mapSchoolSubject,
  mapAcademicYear,
  mapAcademicTerm,
} from "../types/schools";

type ListSchoolsPageParams = {
  cursor: string | null;
  limit: number;
  search?: string;
  sorting: { id: string; desc: boolean }[];
  filters: Record<string, unknown>;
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

export async function getSchool(
  schoolId: string,
): Promise<SchoolConfigResponse> {
  const res = await fetch(`/api/schools/${schoolId}`, {
    method: "GET",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch school");
  }

  return res.json();
}

export async function updateSchool(
  schoolId: string,
  input: { name: string; schoolType?: string; languageOfInstruction?: string },
): Promise<void> {
  const res = await fetch(`/api/schools/${schoolId}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify({
      name: input.name,
      school_type: input.schoolType,
      language_of_instruction: input.languageOfInstruction,
    }),
  });

  if (!res.ok) {
    throw new Error("Failed to update school");
  }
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

export async function updateSchoolGradingBands(
  bands: GradingBandInput[],
): Promise<void> {
  const res = await fetch("/api/schools/grading-bands", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify(
      bands.map((b) => ({
        grade: b.grade,
        scale_type: b.scaleType,
        rubric_level: b.rubricLevel,
        min_score: b.minScore,
        max_score: b.maxScore,
        sort_order: b.sortOrder,
      })),
    ),
  });

  if (!res.ok) {
    throw new Error("Failed to update grading bands");
  }
}

export async function getSchoolSubjects(): Promise<SchoolSubject[]> {
  const res = await fetch("/api/schools/subjects", {
    method: "GET",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch subjects");
  }

  return res.json();
}

export async function upsertSchoolSubject(
  subjects: SchoolSubjectInput[],
): Promise<void> {
  const res = await fetch("/api/schools/subjects", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify(
      subjects.map((s) => ({
        education_level_id: s.educationLevelId,
        code: s.code,
        name: s.name,
        is_compulsory: s.isCompulsory,
        is_active: s.isActive,
      }))
    ),
  });

  if (!res.ok) {
    throw new Error("Failed to save subjects");
  }
}

export async function listAcademicYears(): Promise<AcademicYear[]> {
  const res = await fetch("/api/academic-years", {
    method: "GET",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch academic years");
  }

  return res.json();
}

export async function createAcademicYear(
  input: AcademicYearInput,
): Promise<AcademicYear> {
  const res = await fetch("/api/academic-years", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify({
      year_label: input.yearLabel,
      start_date: input.startDate,
      end_date: input.endDate,
      is_active: input.isActive,
    }),
  });

  if (!res.ok) {
    throw new Error("Failed to create academic year");
  }

  return res.json();
}

export async function updateAcademicYear(
  yearId: string,
  input: AcademicYearInput,
): Promise<void> {
  const res = await fetch(`/api/academic-years/${yearId}`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      credentials: "include",
      body: JSON.stringify({
        year_label: input.yearLabel,
        start_date: input.startDate,
        end_date: input.endDate,
        is_active: input.isActive,
      }),
    },
  );

  if (!res.ok) {
    throw new Error("Failed to update academic year");
  }
}

export async function createAcademicTerm(
  yearId: string,
  input: AcademicTermInput,
): Promise<AcademicTerm> {
  const res = await fetch("/api/terms", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify({
      year_id: yearId,
      term_name: input.termName,
      start_date: input.startDate,
      end_date: input.endDate,
      sort_order: input.sortOrder,
    }),
  });

  if (!res.ok) {
    throw new Error("Failed to create academic term");
  }

  return res.json();
}

export async function updateAcademicTerm(
  yearId: string,
  termId: string,
  input: AcademicTermInput,
): Promise<void> {
  const res = await fetch(`/api/terms/${termId}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify({
      year_id: yearId,
      term_name: input.termName,
      start_date: input.startDate,
      end_date: input.endDate,
      sort_order: input.sortOrder,
    }),
  });

  if (!res.ok) {
    throw new Error("Failed to update academic term");
  }
}

export async function listAcademicTerms(
  yearId: string,
): Promise<{ data: AcademicTerm[]; nextCursor: string | null; hasMore: boolean }> {
  const res = await fetch(`/api/terms?yearId=${encodeURIComponent(yearId)}`, {
    method: "GET",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch academic terms");
  }

  const raw = await res.json();
  const terms = (Array.isArray(raw) ? raw : []).map((t: any) =>
    mapAcademicTerm(t),
  );

  return {
    data: terms,
    nextCursor: null,
    hasMore: false,
  };
}
