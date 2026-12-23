export const parentKeys = {
  all: ["parents"] as const,
  list: () => [...parentKeys.all, "list"] as const,
  detail: (id: string) => [...parentKeys.all, "detail", id] as const,
};
