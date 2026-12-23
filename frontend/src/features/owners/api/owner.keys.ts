export const ownerKeys = {
  all: ["owners"] as const,
  list: () => [...ownerKeys.all, "list"] as const,
  detail: (id: string) => [...ownerKeys.all, "detail", id] as const,
};
