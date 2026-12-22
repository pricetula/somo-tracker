export const classKeys = {
  all: ["classes"] as const,
  gradeYears: () => [...classKeys.all, "grade-years"] as const,
  streams: () => [...classKeys.all, "streams"] as const,
  classes: () => [...classKeys.all, "classes"] as const,
};
