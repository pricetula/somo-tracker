"use client";

import { useRouter } from "next/navigation";

import { GuardiansAddView } from "@/features/guardians";
import { OverlayDialog } from "@/components/shared/overlay/overlay-dialog";

export default function GuardiansAddOverlayPage() {
  const router = useRouter();

  return (
    <OverlayDialog
      title="Create guardian"
      description="Add a new guardian to your school."
    >
      <GuardiansAddView exitHref="/guardians" onExit={() => router.back()} />
    </OverlayDialog>
  );
}
