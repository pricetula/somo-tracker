import { z } from "zod";

export const inviteCreateSchema = z.object({
  email: z.string().email("Invalid email address").max(254, "Email is too long"),
  first_name: z.string().max(255, "First name is too long").optional(),
  last_name: z.string().max(255, "Last name is too long").optional(),
  role: z.enum(["guardian", "teacher", "admin", "owner"]),
});

export type InviteCreateFormValues = z.infer<typeof inviteCreateSchema>;
