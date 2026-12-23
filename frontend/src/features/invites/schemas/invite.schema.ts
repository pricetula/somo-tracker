import { z } from "zod";

export const inviteCreateSchema = z.object({
  email: z.string().email("Invalid email address").max(254, "Email is too long"),
  role: z.enum(["guardian", "teacher", "admin", "owner"]),
});

export type InviteCreateFormValues = z.infer<typeof inviteCreateSchema>;
