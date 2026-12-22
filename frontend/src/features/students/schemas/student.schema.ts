import { z } from "zod";

export const studentCreateSchema = z.object({
  admission_number: z
    .string()
    .min(1, "Admission number is required")
    .max(50, "Admission number must be at most 50 characters"),
  full_name: z
    .string()
    .min(1, "Full name is required")
    .max(255, "Name must be at most 255 characters"),
  date_of_birth: z.string().optional(),
});

export type StudentCreateFormValues = z.infer<typeof studentCreateSchema>;
