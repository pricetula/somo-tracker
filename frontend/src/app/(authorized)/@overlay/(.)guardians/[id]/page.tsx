"use client";

import { useRouter } from "next/navigation";
import { usePathname } from "next/navigation";
import { useGuardian } from "@/features/guardians/hooks/use-guardians";
import { GuardianDetailSheet } from "@/features/guardians/components/guardian-detail-sheet";

export default function GuardianDetailOverlayPage() {
  const router = useRouter();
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
    <GuardianDetailSheet
      guardian={guardian}
      onClose={() => router.push("/guardians")}
    />
  );
}
