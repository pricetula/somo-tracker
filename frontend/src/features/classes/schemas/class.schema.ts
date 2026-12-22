import { z } from "zod";

export const classCreateSchema = z.object({
  grade_year_id: z.string().min(1, "Grade year is required"),
  stream_id: z.string().min(1, "Stream is required"),
  class_name: z
    .string()
    .min(1, "Class name is required")
    .max(100, "Class name must be at most 100 characters"),
});

export type ClassCreateFormValues = z.infer<typeof classCreateSchema>;

export const gradeYearCreateSchema = z.object({
  education_level_id: z.string().min(1, "Education level is required"),
  grade_name: z.string().min(1, "Grade name is required").max(100),
  grade_number: z.number().min(1, "Grade number must be at least 1"),
});

export type GradeYearCreateFormValues = z.infer<typeof gradeYearCreateSchema>;

export const streamCreateSchema = z.object({
  name: z.string().min(1, "Stream name is required").max(100),
  sort_order: z.number().min(0, "Sort order must be at least 0").default(0),
});

export type StreamCreateFormValues = z.infer<typeof streamCreateSchema>;
