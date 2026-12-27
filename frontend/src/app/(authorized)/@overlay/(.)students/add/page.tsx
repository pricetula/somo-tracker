"use client";

import { useRouter } from "next/navigation";

import { StudentsAddView } from "@/features/students";
import { OverlayDialog } from "@/components/shared/overlay/overlay-dialog";

export default function StudentsAddOverlayPage() {
  const router = useRouter();

  return (
    <OverlayDialog
      title="Create student"
      description="Add a new learner to your school."
    >
      <StudentsAddView exitHref="/students" onExit={() => router.back()} />
    </OverlayDialog>
  );
}
