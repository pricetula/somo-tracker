"use client";

import { useRouter } from "next/navigation";

import { AcademicYearTermsAddView } from "@/features/academic-years";
import { OverlayDialog } from "@/components/shared/overlay/overlay-dialog";

export default function AcademicYearAddOverlayPage() {
  const router = useRouter();

  return (
    <OverlayDialog
      title="Create academic year"
      description="Add a new academic year with its terms."
    >
      <AcademicYearTermsAddView
        exitHref="/academic-years"
        onExit={() => router.back()}
      />
    </OverlayDialog>
  );
}
