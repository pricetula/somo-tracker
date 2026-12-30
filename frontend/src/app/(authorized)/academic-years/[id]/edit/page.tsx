"use client";

import { usePathname, useRouter } from "next/navigation";
import AcademicYearTermsEditView from "@/features/academic-years/components/academic-year-terms-edit-view";

export default function AcademicYearEditPage() {
  const router = useRouter();
  const pathname = usePathname();
  const id = pathname.split("/").slice(-2, -1)[0] as string;

  const handleExit = () => {
    router.push("/academic-years");
  };

  if (!id) {
    return null;
  }

  return (
    <div className="space-y-6">
      <header className="space-y-1">
        <h1 className="text-2xl font-semibold">Edit academic year</h1>
        <p className="text-muted-foreground">
          Update the year bounds and terms.
        </p>
      </header>
      <AcademicYearTermsEditView yearId={id} onExit={handleExit} />
    </div>
  );
}
