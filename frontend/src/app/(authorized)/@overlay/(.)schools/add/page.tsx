"use client";

import { useRouter } from "next/navigation";

import { SchoolsAddView } from "@/features/schools";
import { OverlayDialog } from "@/components/shared/overlay/overlay-dialog";

export default function SchoolsAddOverlayPage() {
  const router = useRouter();

  return (
    <OverlayDialog
      title="Create school"
      description="Add a new school to your organization."
    >
      <SchoolsAddView exitHref="/schools" onExit={() => router.back()} />
    </OverlayDialog>
  );
}
