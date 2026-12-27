import { z } from "zod";

export const teacherCreateSchema = z.object({
  employee_number: z
    .string()
    .min(1, "Employee number is required")
    .max(50, "Employee number must be at most 50 characters"),
  full_name: z.string().min(1, "Full name is required").max(255),
});

export type TeacherCreateFormValues = z.infer<typeof teacherCreateSchema>;

export const teacherUpdateSchema = z.object({
  employee_number: z
    .string()
    .min(1, "Employee number is required")
    .max(50, "Employee number must be at most 50 characters")
    .optional(),
  full_name: z.string().min(1, "Full name is required").max(255).optional(),
});

export type TeacherUpdateFormValues = z.infer<typeof teacherUpdateSchema>;
