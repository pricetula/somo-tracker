export const adminKeys = {
  all: ["admins"] as const,
  list: () => [...adminKeys.all, "list"] as const,
  detail: (id: string) => [...adminKeys.all, "detail", id] as const,
};
