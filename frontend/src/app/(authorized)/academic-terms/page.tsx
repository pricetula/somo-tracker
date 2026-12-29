"use client";

import { useSearchParams, usePathname } from "next/navigation";
import { Suspense, useEffect, useState } from "react";
import { AcademicTermsTable } from "@/features/academic-terms/components/academic-terms-table";
import { useActiveAcademicYear } from "@/features/academic-years/hooks/use-academic-years";

export default function AcademicTermsListPage() {
  const searchParams = useSearchParams();
  const pathname = usePathname();
  const yearId = searchParams.get("yearId") || "";
  const { data: activeYear, isLoading: loadingYear } = useActiveAcademicYear();
  const [resolvedYearId, setResolvedYearId] = useState(yearId);

  useEffect(() => {
    if (!resolvedYearId && activeYear) {
      setResolvedYearId(activeYear.id);
    }
  }, [resolvedYearId, activeYear]);

  if (loadingYear && !resolvedYearId) {
    return (
      <div className="h-100 flex items-center justify-center text-muted-foreground">
        Loading academic years…
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Academic Terms</h1>
          <p className="text-muted-foreground text-sm">
            Manage academic terms for your school.
          </p>
        </div>
      </div>

      {resolvedYearId ? (
        <Suspense
          fallback={
            <div className="h-100 flex items-center justify-center text-muted-foreground">
              Loading terms…
            </div>
          }
        >
          <AcademicTermsTable yearId={resolvedYearId} />
        </Suspense>
      ) : (
        <div className="p-4 rounded-lg border border-muted-background bg-muted">
          <p className="text-sm text-muted-foreground">
            No active academic year found. Please create an academic year first.
          </p>
        </div>
      )}
    </div>
  );
}
