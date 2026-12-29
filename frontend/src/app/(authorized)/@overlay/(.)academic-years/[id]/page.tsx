"use client";

import { usePathname } from "next/navigation";
import { useAcademicYear } from "@/features/academic-years/hooks/use-academic-years";
import { AcademicYearDetailContent } from "@/features/academic-years/components/academic-year-detail-content";
import { OverlaySheet } from "@/components/shared/overlay/overlay-sheet";

export default function AcademicYearDetailOverlayPage() {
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
    <OverlaySheet title={year.year_label} description={year.is_active ? "Active year" : "Inactive year"}>
      <AcademicYearDetailContent year={year} />
    </OverlaySheet>
  );
}
