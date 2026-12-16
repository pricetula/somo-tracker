import { z } from "zod";

export const schoolCreateSchema = z.object({
  name: z
    .string()
    .min(1, "School name is required")
    .max(255, "Name must be at most 255 characters"),
  countryId: z.string().optional(),
  educationSystemId: z.string().optional(),
});

export type SchoolCreateFormValues = z.infer<typeof schoolCreateSchema>;
