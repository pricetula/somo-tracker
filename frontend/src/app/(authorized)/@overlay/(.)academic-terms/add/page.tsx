"use client";

import { useRouter } from "next/navigation";

import { AcademicTermAddView } from "@/features/academic-terms";
import { OverlayDialog } from "@/components/shared/overlay/overlay-dialog";

export default function AcademicTermAddOverlayPage() {
  const router = useRouter();

  return (
    <OverlayDialog
      title="Create academic term"
      description="Add a new academic term for your school."
    >
      <AcademicTermAddView
        exitHref="/academic-terms"
        onExit={() => router.back()}
      />
    </OverlayDialog>
  );
}
