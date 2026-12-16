export const schoolKeys = {
  all: ["schools"] as const,
  list: () => [...schoolKeys.all, "list"] as const,
  detail: (schoolId?: string) =>
    schoolId ? [...schoolKeys.all, "detail", schoolId] : [...schoolKeys.all, "active"] as const,
  subjects: () => [...schoolKeys.detail(), "subjects"] as const,
  academicYears: () => [...schoolKeys.detail(), "academic-years"] as const,
};
