import { z } from "zod";

const termSchema = z.object({
  term_name: z.string().min(1, "Term name is required"),
  start_date: z.string().min(1, "Start date is required"),
  end_date: z.string().min(1, "End date is required"),
});

export const academicYearTermsSchema = z.object({
  year_label: z
    .string()
    .min(1, "Year label is required")
    .max(64, "Year label must be at most 64 characters"),
  start_date: z.string().min(1, "Start date is required"),
  end_date: z.string().min(1, "End date is required"),
  terms: z.array(termSchema).min(1, "At least one term is required"),
});

export type AcademicYearTermsFormValues = z.infer<
  typeof academicYearTermsSchema
>;

export type TermDraft = {
  term_name: string;
  start_date: string;
  end_date: string;
};
