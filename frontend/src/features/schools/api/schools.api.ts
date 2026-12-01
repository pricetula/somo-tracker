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

export async function listSchools(): Promise<SchoolResponse[]> {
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

export async function getSchool(schoolId: string): Promise<SchoolConfigResponse> {
  const res = await fetch(`/api/education/schools/${schoolId}`, {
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
  const res = await fetch(`/api/education/schools/${schoolId}`, {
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
  schoolId: string,
  bands: GradingBandInput[],
): Promise<void> {
  const res = await fetch(`/api/education/schools/${schoolId}/grading-bands`, {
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

export async function getSchoolSubjects(schoolId: string): Promise<SchoolSubject[]> {
  const res = await fetch(`/api/education/schools/${schoolId}/subjects`, {
    method: "GET",
    credentials: "include",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch subjects");
  }

  return res.json();
}

export async function upsertSchoolSubject(
  schoolId: string,
  subjects: SchoolSubjectInput[],
): Promise<void> {
  const res = await fetch(`/api/education/schools/${schoolId}/subjects`, {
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


export async function listAcademicYears(schoolId: string): Promise<AcademicYear[]> {
  const res = await fetch(
    `/api/education/schools/${schoolId}/academic-years`,
    {
      method: "GET",
      credentials: "include",
    },
  );

  if (!res.ok) {
    throw new Error("Failed to fetch academic years");
  }

  return res.json();
}

export async function createAcademicYear(
  schoolId: string,
  input: AcademicYearInput,
): Promise<AcademicYear> {
  const res = await fetch(
    `/api/education/schools/${schoolId}/academic-years`,
    {
      method: "POST",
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
    throw new Error("Failed to create academic year");
  }

  return res.json();
}

export async function updateAcademicYear(
  schoolId: string,
  yearId: string,
  input: AcademicYearInput,
): Promise<void> {
  const res = await fetch(
    `/api/education/schools/${schoolId}/academic-years/${yearId}`,
    {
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
  schoolId: string,
  yearId: string,
  input: AcademicTermInput,
): Promise<AcademicTerm> {
  const res = await fetch(
    `/api/education/schools/${schoolId}/academic-years/${yearId}/terms`,
    {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      credentials: "include",
      body: JSON.stringify({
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
  schoolId: string,
  yearId: string,
  termId: string,
  input: AcademicTermInput,
): Promise<void> {
  const res = await fetch(
    `/api/education/schools/${schoolId}/academic-years/${yearId}/terms/${termId}`,
    {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      credentials: "include",
      body: JSON.stringify({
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
