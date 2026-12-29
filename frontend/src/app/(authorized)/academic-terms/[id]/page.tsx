"use client";

import { usePathname } from "next/navigation";
import { useAcademicTerm } from "@/features/academic-terms/hooks/use-academic-terms";
import { AcademicTermDetailContent } from "@/features/academic-terms/components/academic-term-detail-content";

export default function AcademicTermDetailPage() {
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
    <div className="p-6">
      <AcademicTermDetailContent term={term} />
    </div>
  );
}
