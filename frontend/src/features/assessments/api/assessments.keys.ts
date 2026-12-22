export const assessmentKeys = {
  all: ["assessments"] as const,
  list: () => [...assessmentKeys.all, "list"] as const,
  detail: (id: string) => [...assessmentKeys.all, "detail", id] as const,
};

export const assessmentResultKeys = {
  all: ["assessment-results"] as const,
  list: () => [...assessmentResultKeys.all, "list"] as const,
};
