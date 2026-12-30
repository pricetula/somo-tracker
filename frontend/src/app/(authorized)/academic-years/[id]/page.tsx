"use client";

import { usePathname } from "next/navigation";
import { useAcademicYear } from "@/features/academic-years/hooks/use-academic-years";
import { useAcademicTerms } from "@/features/academic-terms/hooks/use-academic-terms";
import { AcademicYearDetailContent } from "@/features/academic-years/components/academic-year-detail-content";

export default function AcademicYearDetailPage() {
  const pathname = usePathname();
  const id = pathname.split("/").pop() as string;
  const { data: year, isLoading: yearLoading, error: yearError } =
    useAcademicYear(id);
  const {
    data: termsPage,
    isLoading: termsLoading,
    error: termsError,
  } = useAcademicTerms(id);

  if (yearLoading || termsLoading) {
    return null;
  }

  if (yearError || !year) {
    return null;
  }

  const terms = termsPage?.data ?? [];

  if (termsError) {
    return (
      <div className="p-6">
        <AcademicYearDetailContent year={year} />
      </div>
    );
  }

  return (
    <div className="p-6">
      <AcademicYearDetailContent year={year} terms={terms} />
    </div>
  );
}
