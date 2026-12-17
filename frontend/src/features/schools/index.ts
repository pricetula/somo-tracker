export { listSchools, listSchoolsPage, getSchool, updateSchool, createSchool, deleteSchool, setActiveSchool, updateSchoolGradingBands, getSchoolSubjects, upsertSchoolSubject, listAcademicYears, listAcademicTerms, createAcademicYear, updateAcademicYear, createAcademicTerm, updateAcademicTerm } from "./api/schools.api";
export { schoolKeys } from "./api/schools.keys";
export { useSchools, useSchool, useSchoolSubjects, useAcademicYears, useAcademicTerms, useUpdateSchool, useUpdateSchoolGradingBands, useUpsertSchoolSubject, useCreateSchool, useDeleteSchool, useSetActiveSchool, useCreateAcademicYear, useUpdateAcademicYear, useCreateAcademicTerm, useUpdateAcademicTerm } from "./hooks/use-schools";
export { default as SchoolsAddView } from "./components/schools-add-view";
export { SchoolsAddDialog } from "./components/schools-add-dialog";
export type { School, GradingBand, SchoolSubject, AcademicYear, AcademicTerm, GradingBandInput, SchoolSubjectInput, AcademicYearInput, AcademicTermInput } from "./types/schools";
