"use client";

import { useRouter } from "next/navigation";

import { ClassesAddView } from "@/features/classes";
import { OverlayDialog } from "@/components/shared/overlay/overlay-dialog";

export default function ClassesAddOverlayPage() {
  const router = useRouter();

  return (
    <OverlayDialog
      title="Create class"
      description="Add a new class to your school."
    >
      <ClassesAddView exitHref="/classes" onExit={() => router.back()} />
    </OverlayDialog>
  );
}
