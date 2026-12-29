export const academicTermKeys = {
  all: ["academicTerms"] as const,
  list: (yearId: string) => [...academicTermKeys.all, "list", yearId] as const,
  detail: (id: string) => [...academicTermKeys.all, "detail", id] as const,
};
