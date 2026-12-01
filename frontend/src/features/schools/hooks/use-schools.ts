import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createAcademicTerm,
  createAcademicYear,
  getSchool,
  getSchoolSubjects,
  listAcademicYears,
  listSchools,
  updateAcademicYear,
  updateAcademicTerm,
  updateSchool,
  updateSchoolGradingBands,
  upsertSchoolSubject,
} from "../api/schools.api";
import { schoolKeys } from "../api/schools.keys";
import type {
  AcademicTermInput,
  AcademicYearInput,
  GradingBandInput,
  SchoolSubjectInput,
} from "../types/schools";

export function useSchools() {
  return useQuery({
    queryKey: schoolKeys.list(),
    queryFn: listSchools,
    staleTime: 5 * 60 * 1000,
  });
}

export function useSchool(schoolId: string) {
  return useQuery({
    queryKey: schoolKeys.detail(schoolId),
    queryFn: () => getSchool(schoolId),
    enabled: !!schoolId,
    staleTime: 5 * 60 * 1000,
  });
}

export function useSchoolSubjects(schoolId: string) {
  return useQuery({
    queryKey: schoolKeys.subjects(schoolId),
    queryFn: () => getSchoolSubjects(schoolId),
    enabled: !!schoolId,
    staleTime: 5 * 60 * 1000,
  });
}

export function useAcademicYears(schoolId: string) {
  return useQuery({
    queryKey: schoolKeys.academicYears(schoolId),
    queryFn: () => listAcademicYears(schoolId),
    enabled: !!schoolId,
    staleTime: 5 * 60 * 1000,
  });
}

export function useUpdateSchool() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ schoolId, input }: { schoolId: string; input: { name: string; schoolType?: string; languageOfInstruction?: string } }) =>
      updateSchool(schoolId, input),
    onSuccess: (_, { schoolId }) => {
      queryClient.invalidateQueries({ queryKey: schoolKeys.detail(schoolId) });
      queryClient.invalidateQueries({ queryKey: schoolKeys.list() });
    },
  });
}

export function useUpdateSchoolGradingBands() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ schoolId, bands }: { schoolId: string; bands: GradingBandInput[] }) =>
      updateSchoolGradingBands(schoolId, bands),
    onSuccess: (_, { schoolId }) => {
      queryClient.invalidateQueries({ queryKey: schoolKeys.detail(schoolId) });
    },
  });
}

export function useUpsertSchoolSubject() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ schoolId, subjects }: { schoolId: string; subjects: SchoolSubjectInput[] }) =>
      upsertSchoolSubject(schoolId, subjects),
    onSuccess: (_, { schoolId }) => {
      queryClient.invalidateQueries({ queryKey: schoolKeys.subjects(schoolId) });
      queryClient.invalidateQueries({ queryKey: schoolKeys.detail(schoolId) });
    },
  });
}

export function useCreateAcademicYear() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ schoolId, input }: { schoolId: string; input: AcademicYearInput }) =>
      createAcademicYear(schoolId, input),
    onSuccess: (_, { schoolId }) => {
      queryClient.invalidateQueries({ queryKey: schoolKeys.academicYears(schoolId) });
      queryClient.invalidateQueries({ queryKey: schoolKeys.detail(schoolId) });
    },
  });
}

export function useUpdateAcademicYear() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ schoolId, yearId, input }: { schoolId: string; yearId: string; input: AcademicYearInput }) =>
      updateAcademicYear(schoolId, yearId, input),
    onSuccess: (_, { schoolId }) => {
      queryClient.invalidateQueries({ queryKey: schoolKeys.academicYears(schoolId) });
      queryClient.invalidateQueries({ queryKey: schoolKeys.detail(schoolId) });
    },
  });
}

export function useCreateAcademicTerm() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ schoolId, yearId, input }: { schoolId: string; yearId: string; input: AcademicTermInput }) =>
      createAcademicTerm(schoolId, yearId, input),
    onSuccess: (_, { schoolId, yearId }) => {
      queryClient.invalidateQueries({ queryKey: schoolKeys.academicYears(schoolId) });
      queryClient.invalidateQueries({ queryKey: schoolKeys.detail(schoolId) });
    },
  });
}

export function useUpdateAcademicTerm() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ schoolId, yearId, termId, input }: { schoolId: string; yearId: string; termId: string; input: AcademicTermInput }) =>
      updateAcademicTerm(schoolId, yearId, termId, input),
    onSuccess: (_, { schoolId }) => {
      queryClient.invalidateQueries({ queryKey: schoolKeys.academicYears(schoolId) });
      queryClient.invalidateQueries({ queryKey: schoolKeys.detail(schoolId) });
    },
  });
}
