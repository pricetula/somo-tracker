"use client";

import { usePathname } from "next/navigation";
import { useGuardian } from "@/features/guardians/hooks/use-guardians";
import { GuardianDetailContent } from "@/features/guardians/components/guardian-detail-content";

export default function GuardianDetailPage() {
  const pathname = usePathname();
  const id = pathname.split("/").pop() as string;
  const { data: guardian, isLoading, error } = useGuardian(id);

  if (isLoading) {
    return (
      <div className="flex h-full items-center justify-center">
        Loading guardian details…
      </div>
    );
  }

  if (error || !guardian) {
    return (
      <div className="flex flex-col items-center justify-center text-center p-10">
        <h2 className="text-lg font-semibold">Guardian not found</h2>
        <p className="text-muted-foreground mt-2">
          The guardian you requested could not be found.
        </p>
      </div>
    );
  }

  return (
    <div className="p-6">
      <GuardianDetailContent guardian={guardian} />
    </div>
  );
}
