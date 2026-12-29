import { z } from "zod";

export const academicYearCreateSchema = z.object({
  year_label: z
    .string()
    .min(1, "Year label is required")
    .max(64, "Year label must be at most 64 characters"),
  start_date: z.string().min(1, "Start date is required"),
  end_date: z.string().min(1, "End date is required"),
  is_active: z.boolean().optional(),
  is_locked: z.boolean().optional(),
});

export type AcademicYearCreateFormValues = z.infer<
  typeof academicYearCreateSchema
>;
