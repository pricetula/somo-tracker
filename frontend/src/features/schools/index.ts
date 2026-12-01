export { listSchools, getSchool, updateSchool, updateSchoolGradingBands, getSchoolSubjects, upsertSchoolSubject, listAcademicYears, listAcademicTerms, createAcademicYear, updateAcademicYear, createAcademicTerm, updateAcademicTerm } from "./api/schools.api";
export { schoolKeys } from "./api/schools.keys";
export { useSchools, useSchool, useSchoolSubjects, useAcademicYears, useAcademicTerms, useUpdateSchool, useUpdateSchoolGradingBands, useUpsertSchoolSubject, useCreateAcademicYear, useUpdateAcademicYear, useCreateAcademicTerm, useUpdateAcademicTerm } from "./hooks/use-schools";
export type { School, GradingBand, SchoolSubject, AcademicYear, AcademicTerm, GradingBandInput, SchoolSubjectInput, AcademicYearInput, AcademicTermInput } from "./types/schools";
