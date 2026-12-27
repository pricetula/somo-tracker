"use client";

import { useRouter } from "next/navigation";

import { TeachersAddView } from "@/features/teachers";
import { OverlayDialog } from "@/components/shared/overlay/overlay-dialog";

export default function TeachersAddOverlayPage() {
  const router = useRouter();

  return (
    <OverlayDialog
      title="Create teacher"
      description="Add a new teacher to your school."
    >
      <TeachersAddView exitHref="/teachers" onExit={() => router.back()} />
    </OverlayDialog>
  );
}
