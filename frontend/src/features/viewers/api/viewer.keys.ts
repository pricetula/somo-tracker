export const viewerKeys = {
  all: ["viewers"] as const,
  list: () => [...viewerKeys.all, "list"] as const,
  detail: (id: string) => [...viewerKeys.all, "detail", id] as const,
};
