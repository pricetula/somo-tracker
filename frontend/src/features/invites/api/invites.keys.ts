export const inviteKeys = {
  all: ["invites"] as const,
  list: () => [...inviteKeys.all, "list"] as const,
};
