"use client";

import { usePathname } from "next/navigation";
import { useAcademicYear } from "@/features/academic-years/hooks/use-academic-years";
import { AcademicYearDetailContent } from "@/features/academic-years/components/academic-year-detail-content";

export default function AcademicYearDetailPage() {
  const pathname = usePathname();
  const id = pathname.split("/").pop() as string;
  const { data: year, isLoading, error } = useAcademicYear(id);

  if (isLoading) {
    return null;
  }

  if (error || !year) {
    return null;
  }

  return (
    <div className="p-6">
      <AcademicYearDetailContent year={year} />
    </div>
  );
}
