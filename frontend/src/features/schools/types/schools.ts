import type { components } from "@/lib/generated/api";

export type SchoolResponse = components["schemas"]["service.SchoolResponse"];
export type SchoolListResponse = components["schemas"]["service.SchoolListResponse"];
export type SchoolConfigResponse = components["schemas"]["service.SchoolConfigResponse"];
export type GradingScaleResponse = components["schemas"]["service.GradingScaleResponse"];
export type GradingBandResponse = components["schemas"]["service.GradingBandResponse"];
export type SchoolSubjectResponse = components["schemas"]["service.SchoolSubjectResponse"];
export type AcademicYearResponse = components["schemas"]["internal_schools_service.AcademicYearResponse"];
export type AcademicTermResponse = {
  id: string;
  school_id: string;
  academic_year_id: string;
  term_name: string;
  start_date: string;
  end_date: string;
  sort_order: number;
  created_at: string;
};

export interface School {
  id: any;
  organizationId: string;
  name: string;
  countryId: any;
  countryCode: any;
  educationSystemId: any;
  schoolType: any;
  languageOfInstruction: any;
  status: string;
  createdAt: string;
  updatedAt: string;
}

export interface GradingBand {
  id: any;
  schoolGradingScaleId: any;
  grade: string;
  scaleType: string;
  rubricLevel: any;
  minScore: string;
  maxScore: string;
  sortOrder: number;
}

export interface SchoolSubject {
  id: any;
  schoolId: string;
  educationLevelId: string;
  code: string;
  name: string;
  isCompulsory: boolean;
  isActive: boolean;
}

export interface AcademicYear {
  id: any;
  schoolId: string;
  yearLabel: string;
  startDate: string;
  endDate: string;
  isActive: boolean;
}

export interface AcademicTerm {
  id: any;
  schoolId: string;
  academicYearId: string;
  termName: string;
  startDate: string;
  endDate: string;
  sortOrder: number;
}

export interface GradingBandInput {
  id?: string;
  grade: string;
  scaleType: string;
  rubricLevel?: string;
  minScore: string;
  maxScore: string;
  sortOrder: number;
}

export interface SchoolSubjectInput {
  id?: string;
  educationLevelId: string;
  code: string;
  name: string;
  isCompulsory: boolean;
  isActive: boolean;
}

export interface AcademicYearInput {
  yearLabel: string;
  startDate: string;
  endDate: string;
  isActive: boolean;
}

export interface AcademicTermInput {
  termName: string;
  startDate: string;
  endDate: string;
  sortOrder: number;
}

export function mapSchool(school: SchoolResponse): School {
  return {
    id: school.id ?? "",
    organizationId: school.organization_id ?? "",
    name: school.name ?? "",
    countryId: ((((((school.country_id as string) ?? "") as string) as string) as string) as string) as string ?? "",
    countryCode: ((((((school.country_code as string) ?? "") as string) as string) as string) as string) as string ?? "",
    educationSystemId: ((((((school.education_system_id as string) ?? "") as string) as string) as string) as string) as string ?? "",
    schoolType: ((((((school.school_type as string) ?? "") as string) as string) as string) as string) as string ?? "",
    languageOfInstruction: ((((((school.language_of_instruction as string) ?? "") as string) as string) as string) as string) as string ?? "",
    status: school.status ?? "",
    createdAt: school.created_at ?? "",
    updatedAt: school.updated_at ?? "",
  };
}

export function mapGradingBand(band: GradingBandResponse): GradingBand {
  return {
    id: band.id ?? "",
    schoolGradingScaleId: band.school_grading_scale_id ?? "",
    grade: band.grade ?? "",
    scaleType: band.scale_type ?? "",
    rubricLevel: band.rubric_level,
    minScore: band.min_score ?? "",
    maxScore: band.max_score ?? "",
    sortOrder: band.sort_order ?? 0,
  };
}

export function mapSchoolSubject(subject: SchoolSubjectResponse): SchoolSubject {
  return {
    id: subject.id ?? "",
    schoolId: subject.school_id ?? "",
    educationLevelId: subject.education_level_id ?? "",
    code: subject.code ?? "",
    name: subject.name ?? "",
    isCompulsory: subject.is_compulsory ?? false,
    isActive: subject.is_active ?? false,
  };
}

export function mapAcademicYear(year: AcademicYearResponse): AcademicYear {
  return {
    id: year.id ?? "",
    schoolId: year.school_id ?? "",
    yearLabel: year.year_label ?? "",
    startDate: year.start_date ?? "",
    endDate: year.end_date ?? "",
    isActive: year.is_active ?? false,
  };
}

export function mapAcademicTerm(term: AcademicTermResponse): AcademicTerm {
  return {
    id: term.id ?? "",
    schoolId: term.school_id ?? "",
    academicYearId: term.academic_year_id ?? "",
    termName: term.term_name ?? "",
    startDate: term.start_date ?? "",
    endDate: term.end_date ?? "",
    sortOrder: term.sort_order ?? 0,
  };
}
