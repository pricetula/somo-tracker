export { listSchools, listSchoolsPage, createSchool, deleteSchool, setActiveSchool } from "./api/schools.api";
export { schoolKeys } from "./api/schools.keys";
export { useSchools, useCreateSchool, useDeleteSchool, useSetActiveSchool } from "./hooks/use-schools";
export { default as SchoolsAddView } from "./components/schools-add-view";
export type { School } from "./types/schools";
