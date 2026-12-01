import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createAcademicTerm,
  createAcademicYear,
  getSchool,
  getSchoolSubjects,
  listAcademicTerms,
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

export function useSchool() {
  return useQuery({
    queryKey: schoolKeys.detail(),
    queryFn: () => getSchool(),
    staleTime: 5 * 60 * 1000,
  });
}

export function useSchoolSubjects() {
  return useQuery({
    queryKey: schoolKeys.subjects(),
    queryFn: () => getSchoolSubjects(),
    staleTime: 5 * 60 * 1000,
  });
}

export function useAcademicYears() {
  return useQuery({
    queryKey: schoolKeys.academicYears(),
    queryFn: () => listAcademicYears(),
    staleTime: 5 * 60 * 1000,
  });
}

export function useAcademicTerms(yearId: string) {
  return useQuery({
    queryKey: [...schoolKeys.academicYears(), "terms", yearId],
    queryFn: () => listAcademicTerms(yearId),
    enabled: !!yearId,
    staleTime: 5 * 60 * 1000,
  });
}

export function useUpdateSchool() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: { name: string; schoolType?: string; languageOfInstruction?: string }) =>
      updateSchool(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: schoolKeys.detail() });
      queryClient.invalidateQueries({ queryKey: schoolKeys.list() });
    },
  });
}

export function useUpdateSchoolGradingBands() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (bands: GradingBandInput[]) =>
      updateSchoolGradingBands(bands),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: schoolKeys.detail() });
    },
  });
}

export function useUpsertSchoolSubject() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (subjects: SchoolSubjectInput[]) =>
      upsertSchoolSubject(subjects),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: schoolKeys.subjects() });
      queryClient.invalidateQueries({ queryKey: schoolKeys.detail() });
    },
  });
}

export function useCreateAcademicYear() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: AcademicYearInput) =>
      createAcademicYear(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: schoolKeys.academicYears() });
      queryClient.invalidateQueries({ queryKey: schoolKeys.detail() });
    },
  });
}

export function useUpdateAcademicYear() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ yearId, input }: { yearId: string; input: AcademicYearInput }) =>
      updateAcademicYear(yearId, input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: schoolKeys.academicYears() });
      queryClient.invalidateQueries({ queryKey: schoolKeys.detail() });
    },
  });
}

export function useCreateAcademicTerm() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ yearId, input }: { yearId: string; input: AcademicTermInput }) =>
      createAcademicTerm(yearId, input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: schoolKeys.academicYears() });
      queryClient.invalidateQueries({ queryKey: schoolKeys.detail() });
    },
  });
}

export function useUpdateAcademicTerm() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ yearId, termId, input }: { yearId: string; termId: string; input: AcademicTermInput }) =>
      updateAcademicTerm(yearId, termId, input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: schoolKeys.academicYears() });
      queryClient.invalidateQueries({ queryKey: schoolKeys.detail() });
    },
  });
}
