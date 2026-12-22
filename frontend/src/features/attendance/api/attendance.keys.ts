export const attendanceKeys = {
  all: ["attendance"] as const,
  list: () => [...attendanceKeys.all, "list"] as const,
  byDate: (date: string) => [...attendanceKeys.all, "date", date] as const,
  byStudent: (studentId: string) => [
    ...attendanceKeys.all,
    "student",
    studentId,
  ] as const,
};
