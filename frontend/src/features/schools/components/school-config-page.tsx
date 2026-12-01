"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import * as z from "zod";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";
import {
  useSchool,
  useAcademicYears,
  useCreateAcademicYear,
  useUpdateAcademicYear,
  useUpdateSchool,
  useUpdateSchoolGradingBands,
  useUpsertSchoolSubject,
  type School,
  type GradingBand,
  type SchoolSubject,
  type AcademicYear,
} from "@/features/schools";
import { GradingBandsEditor } from "./grading-bands-editor";
import { SubjectsEditor } from "./subjects-editor";
import { AcademicYearsEditor } from "./academic-years-editor";

const schoolUpdateSchema = z.object({
  name: z.string().min(1, "School name is required"),
  schoolType: z.string().optional(),
  languageOfInstruction: z.string().optional(),
});

interface SchoolConfigPageProps {
  schoolId: string;
}

export function SchoolConfigPage({ schoolId }: SchoolConfigPageProps) {
  const { data: schoolData, isPending: schoolPending } = useSchool(schoolId);
  const updateSchoolMutation = useUpdateSchool();
  const updateGradingBandsMutation = useUpdateSchoolGradingBands();
  const upsertSubjectMutation = useUpsertSchoolSubject();
  const { data: academicYears, isPending: yearsPending } = useAcademicYears(
    schoolId,
  );
  const createAcademicYearMutation = useCreateAcademicYear();
  const updateAcademicYearMutation = useUpdateAcademicYear();

  const school = schoolData?.school;

  const form = useForm<{
    name: string;
    schoolType?: string;
    languageOfInstruction?: string;
  }>({
    resolver: zodResolver(schoolUpdateSchema),
    defaultValues: {
      name: school?.name ?? "",
      schoolType: school?.school_type,
      languageOfInstruction: school?.language_of_instruction,
    },
  });

  const handleSubmit = async (values: z.infer<typeof schoolUpdateSchema>) => {
    try {
      await updateSchoolMutation.mutateAsync({
        schoolId,
        input: {
          name: values.name,
          schoolType: values.schoolType,
          languageOfInstruction: values.languageOfInstruction,
        },
      });
    } catch (err) {
      console.error("Failed to update school", err);
    }
  };

  const handleSaveAcademicYears = async (years: AcademicYear[]) => {
    const creates = years.filter((y) => !y.id);
    const updates = years.filter((y) => !!y.id);

    try {
      await Promise.all([
        ...creates.map((y) =>
          createAcademicYearMutation.mutateAsync({
            schoolId,
            input: {
              yearLabel: y.yearLabel,
              startDate: y.startDate,
              endDate: y.endDate,
              isActive: y.isActive,
            },
          }),
        ),
        ...updates.map((y) =>
          updateAcademicYearMutation.mutateAsync({
            schoolId,
            yearId: y.id,
            input: {
              yearLabel: y.yearLabel,
              startDate: y.startDate,
              endDate: y.endDate,
              isActive: y.isActive,
            },
          }),
        ),
      ]);
    } catch (err) {
      console.error("Failed to save academic years", err);
    }
  };

  if (schoolPending || yearsPending) {
    return (
      <div className="flex items-center justify-center min-h-screen p-4">
        <div className="animate-pulse rounded-full h-8 w-8 bg-muted" />
      </div>
    );
  }

  if (!school) {
    return (
      <div className="flex items-center justify-center min-h-screen p-4">
        <div className="text-center">
          <h2 className="text-xl font-semibold">School not found</h2>
          <p className="text-muted-foreground mt-2">
            The requested school could not be found.
          </p>
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-6">
        <div>
          <h1 className="text-2xl font-semibold">School Configuration</h1>
          <p className="text-muted-foreground">
            Configure grading scales, subjects, and academic terms for{" "}
            <span className="font-medium">{school.name}</span>
          </p>
        </div>
        <Button
          onClick={() => form.handleSubmit(handleSubmit)}
          disabled={updateSchoolMutation.isPending}
          className="w-full lg:w-auto"
        >
          {updateSchoolMutation.isPending ? "Saving…" : "Save School Info"}
        </Button>
      </div>

      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-6">
        <Separator>Basic Information</Separator>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          <div className="space-y-2">
            <Label htmlFor="school_name">School Name</Label>
            <Input
              id="school_name"
              {...form.register("name")}
              disabled={updateSchoolMutation.isPending}
            />
            {form.formState.errors.name && (
              <p className="text-sm text-destructive">
                {form.formState.errors.name.message}
              </p>
            )}
          </div>

          <div className="space-y-2">
            <Label htmlFor="school_type">School Type</Label>
            <Input
              id="school_type"
              placeholder="e.g. Public, Private, Boarding"
              {...form.register("schoolType")}
              disabled={updateSchoolMutation.isPending}
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="language_of_instruction">
              Language of Instruction
            </Label>
            <Input
              id="language_of_instruction"
              placeholder="e.g. English"
              {...form.register("languageOfInstruction")}
              disabled={updateSchoolMutation.isPending}
            />
          </div>
        </div>

        <Separator>Grading Scale</Separator>
        <p className="text-sm text-muted-foreground">
          Edit the grading bands for this school&apos;s active grading scale.
        </p>
        <GradingBandsEditor
          bands={(schoolData?.grading_bands ?? []).map((b) => ({
            id: b.id ?? "",
            grade: b.grade ?? "",
            scaleType: b.scale_type ?? "",
            rubricLevel: b.rubric_level,
            minScore: b.min_score ?? "",
            maxScore: b.max_score ?? "",
            sortOrder: b.sort_order ?? 0,
          })) as GradingBand[]}
          onSave={(bands) =>
            updateGradingBandsMutation.mutateAsync({
              schoolId,
              bands: bands.map((b) => ({
                id: b.id,
                grade: b.grade,
                scaleType: b.scaleType,
                rubricLevel: b.rubricLevel,
                minScore: b.minScore,
                maxScore: b.maxScore,
                sortOrder: b.sortOrder,
              })),
            })
          }
          isPending={updateGradingBandsMutation.isPending}
        />

        <Separator>Subjects</Separator>
        <p className="text-sm text-muted-foreground">
          Configure which subjects are compulsory and active for this school.
        </p>
        <SubjectsEditor
          subjects={(schoolData?.subjects ?? []).map((s) => ({
            id: s.id ?? "",
            schoolId: s.school_id ?? "",
            educationLevelId: s.education_level_id ?? "",
            code: s.code ?? "",
            name: s.name ?? "",
            isCompulsory: s.is_compulsory,
            isActive: s.is_active,
          })) as SchoolSubject[]}
          onSave={(subjects) =>
            upsertSubjectMutation.mutateAsync({
              schoolId,
              subjects: subjects.map((s) => ({
                id: s.id,
                educationLevelId: s.educationLevelId,
                code: s.code,
                name: s.name,
                isCompulsory: s.isCompulsory,
                isActive: s.isActive,
              })),
            })
          }
          isPending={upsertSubjectMutation.isPending}
        />

        <Separator>Academic Years</Separator>
        <p className="text-sm text-muted-foreground">
          Configure the academic years for this school.
        </p>
        <AcademicYearsEditor
          years={(academicYears ?? []).map((y) => ({
            id: y.id ?? "",
            schoolId: y.schoolId ?? "",
            yearLabel: y.yearLabel,
            startDate: y.startDate,
            endDate: y.endDate,
            isActive: y.isActive,
          })) as AcademicYear[]}
          schoolId={schoolId}
          onSave={handleSaveAcademicYears}
          isPending={
            updateAcademicYearMutation.isPending ||
            createAcademicYearMutation.isPending
          }
        />
      </form>
    </div>
  );
}
