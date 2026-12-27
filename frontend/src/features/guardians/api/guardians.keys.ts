export const guardianKeys = {
  all: ["guardians"] as const,
  list: () => [...guardianKeys.all, "list"] as const,
  detail: (id: string) => [...guardianKeys.all, "detail", id] as const,
  studentGuardians: () => [...guardianKeys.all, "student-guardians"] as const,
};
