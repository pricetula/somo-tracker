"use client";

import { usePathname } from "next/navigation";
import { useAcademicTerm } from "@/features/academic-terms/hooks/use-academic-terms";
import { AcademicTermDetailContent } from "@/features/academic-terms/components/academic-term-detail-content";
import { OverlaySheet } from "@/components/shared/overlay/overlay-sheet";

export default function AcademicTermDetailOverlayPage() {
  const pathname = usePathname();
  const id = pathname.split("/").pop() as string;
  const { data: term, isLoading, error } = useAcademicTerm(id);

  if (isLoading) {
    return null;
  }

  if (error || !term) {
    return null;
  }

  return (
    <OverlaySheet title={term.term_name} description={term.is_active ? "Active term" : "Inactive term"}>
      <AcademicTermDetailContent term={term} />
    </OverlaySheet>
  );
}
