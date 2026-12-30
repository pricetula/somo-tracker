"use client";

import { usePathname, useRouter } from "next/navigation";
import { useAcademicYear } from "@/features/academic-years/hooks/use-academic-years";
import { useAcademicTerms } from "@/features/academic-terms/hooks/use-academic-terms";
import { AcademicYearDetailContent } from "@/features/academic-years/components/academic-year-detail-content";
import { Button } from "@/components/ui/button";

export default function AcademicYearDetailPage() {
  const router = useRouter();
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

  const handleEdit = () => {
    router.push(`/academic-years/${id}/edit`);
  };

  return (
    <div className="p-6">
      <div className="flex items-center justify-between mb-6">
        <AcademicYearDetailContent year={year} terms={terms} />
        <Button type="button" onClick={handleEdit}>
          Edit year
        </Button>
      </div>
    </div>
  );
}
