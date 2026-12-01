export const schoolKeys = {
  all: ["schools"] as const,
  list: () => [...schoolKeys.all, "list"] as const,
  detail: (schoolId: string) => [...schoolKeys.all, "detail", schoolId] as const,
  subjects: (schoolId: string) => [...schoolKeys.detail(schoolId), "subjects"] as const,
  academicYears: (schoolId: string) => [...schoolKeys.detail(schoolId), "academic-years"] as const,
};
