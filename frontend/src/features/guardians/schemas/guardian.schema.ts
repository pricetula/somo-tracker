import { z } from "zod";

export const guardianCreateSchema = z.object({
  full_name: z.string().min(1, "Full name is required").max(255),
  phone: z.string().min(1, "Phone number is required").max(50),
  email: z.string().email("Invalid email address").max(254).optional(),
  relationship: z.string().min(1, "Relationship is required").max(100),
  address: z.string().max(500).optional(),
  is_emergency_contact: z.boolean().optional(),
});

export type GuardianCreateFormValues = z.infer<typeof guardianCreateSchema>;

export const guardianUpdateSchema = z.object({
  full_name: z.string().min(1, "Full name is required").max(255).optional(),
  phone: z.string().min(1, "Phone number is required").max(50).optional(),
  email: z.string().email("Invalid email address").max(254).optional(),
  relationship: z.string().min(1, "Relationship is required").max(100).optional(),
  address: z.string().max(500).optional(),
  is_emergency_contact: z.boolean().optional(),
});

export type GuardianUpdateFormValues = z.infer<typeof guardianUpdateSchema>;

export const studentGuardianSchema = z.object({
  student_id: z.string().min(1, "Student is required"),
  guardian_id: z.string().min(1, "Guardian is required"),
  is_primary: z.boolean().default(false),
});

export type StudentGuardianFormValues = z.infer<typeof studentGuardianSchema>;
