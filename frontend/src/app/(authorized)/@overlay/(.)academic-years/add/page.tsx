"use client";

import { useRouter } from "next/navigation";

import { AcademicYearAddView } from "@/features/academic-years";
import { OverlayDialog } from "@/components/shared/overlay/overlay-dialog";

export default function AcademicYearAddOverlayPage() {
  const router = useRouter();

  return (
    <OverlayDialog
      title="Create academic year"
      description="Add a new academic year for your school."
    >
      <AcademicYearAddView
        exitHref="/academic-years"
        onExit={() => router.back()}
      />
    </OverlayDialog>
  );
}
