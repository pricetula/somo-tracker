const SUBJECT_KEYS_BASE = ["subjects"] as const;

export const subjectKeys = {
  all: SUBJECT_KEYS_BASE,
  system: {
    all: [...SUBJECT_KEYS_BASE, "system"] as const,
    list: (educationSystemId: string) =>
      [...SUBJECT_KEYS_BASE, "system", "list", educationSystemId] as const,
  },
  school: {
    all: [...SUBJECT_KEYS_BASE, "school"] as const,
    list: (educationLevelId?: string) =>
      [...SUBJECT_KEYS_BASE, "school", "list", educationLevelId ?? "all"] as const,
    detail: (subjectId: string) =>
      [...SUBJECT_KEYS_BASE, "school", "detail", subjectId] as const,
  },
};