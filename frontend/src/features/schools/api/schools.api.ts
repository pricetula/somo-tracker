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

export async function listSchools(): Promise<School[]> {
  const res = await fetch("/api/education/schools", {
    method: "GET",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch schools");
  }

  const raw = (await res.json()) as SchoolListResponse;
  return (raw.schools ?? []).map(mapSchool);
}

export async function getSchool(): Promise<SchoolConfigResponse> {
  const res = await fetch("/api/education/schools/config", {
    method: "GET",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch school");
  }

  return res.json();
}

export async function updateSchool(
  input: { name: string; schoolType?: string; languageOfInstruction?: string },
): Promise<void> {
  const res = await fetch("/api/education/schools/config", {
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

export async function updateSchoolGradingBands(
  bands: GradingBandInput[],
): Promise<void> {
  const res = await fetch("/api/education/schools/grading-bands", {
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
  const res = await fetch("/api/education/schools/subjects", {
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
  const res = await fetch("/api/education/schools/subjects", {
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
  const res = await fetch("/api/education/schools/academic-years", {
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
  const res = await fetch("/api/education/schools/academic-years", {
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
  const res = await fetch(`/api/education/schools/academic-years/${yearId}`, {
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
  const res = await fetch(
    `/api/education/schools/academic-years/${yearId}/terms`,
    {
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
    },
  );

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
  const res = await fetch(
    `/api/education/schools/academic-years/${yearId}/terms/${termId}`,
    {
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
    },
  );

  if (!res.ok) {
    throw new Error("Failed to update academic term");
  }
}

export async function listAcademicTerms(
  yearId: string,
): Promise<{ data: AcademicTerm[]; nextCursor: string | null; hasMore: boolean }> {
  const res = await fetch(
    `/api/education/schools/academic-years/${yearId}/terms`,
    {
      method: "GET",
      credentials: "include",
    },
  );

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
