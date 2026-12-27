"use client";

import { usePathname } from "next/navigation";
import { useGuardian } from "@/features/guardians/hooks/use-guardians";
import { GuardianDetailContent } from "@/features/guardians/components/guardian-detail-content";
import { OverlaySheet } from "@/components/shared/overlay/overlay-sheet";

export default function GuardianDetailOverlayPage() {
  const pathname = usePathname();
  const id = pathname.split("/").pop() as string;
  const { data: guardian, isLoading, error } = useGuardian(id);

  if (isLoading) {
    return null;
  }

  if (error || !guardian) {
    return null;
  }

  return (
    <OverlaySheet title={guardian.full_name} description={guardian.email ?? "No email"}>
      <GuardianDetailContent guardian={guardian} />
    </OverlaySheet>
  );
}
