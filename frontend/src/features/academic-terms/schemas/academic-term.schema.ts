import { z } from "zod";

export const academicTermCreateSchema = z.object({
  year_id: z.string().min(1, "Academic year is required"),
  term_name: z
    .string()
    .min(1, "Term name is required")
    .max(128, "Term name must be at most 128 characters"),
  start_date: z.string().min(1, "Start date is required"),
  end_date: z.string().min(1, "End date is required"),
  sort_order: z.number().min(0, "Sort order must be at least 0"),
  is_active: z.boolean().optional(),
  is_locked: z.boolean().optional(),
});

export type AcademicTermCreateFormValues = z.infer<
  typeof academicTermCreateSchema
>;
