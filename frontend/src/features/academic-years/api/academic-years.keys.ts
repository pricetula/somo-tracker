export const academicYearKeys = {
  all: ["academicYears"] as const,
  list: () => [...academicYearKeys.all, "list"] as const,
  detail: (id: string) => [...academicYearKeys.all, "detail", id] as const,
};
