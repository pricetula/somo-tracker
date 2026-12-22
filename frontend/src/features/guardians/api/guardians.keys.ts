export const guardianKeys = {
  all: ["guardians"] as const,
  list: () => [...guardianKeys.all, "list"] as const,
  studentGuardians: () => [...guardianKeys.all, "student-guardians"] as const,
};
