export const schoolKeys = {
  all: ["schools"] as const,
  list: () => [...schoolKeys.all, "list"] as const,
  detail: () => [...schoolKeys.all, "active"] as const,
  subjects: () => [...schoolKeys.detail(), "subjects"] as const,
  academicYears: () => [...schoolKeys.detail(), "academic-years"] as const,
};
