"use client";

import { useRouter } from "next/navigation";
import { usePathname } from "next/navigation";
import { useOwner } from "@/features/owners/hooks/use-owners";
import { OwnerDetailContent } from "@/features/owners/components/owner-detail-content";

export default function OwnerDetailPage() {
  const router = useRouter();
  const pathname = usePathname();
  const id = pathname.split("/").pop() as string;
  const { data: owner, isLoading, error } = useOwner(id);

  if (isLoading) {
    return (
      <div className="flex h-full items-center justify-center">
        Loading owner details…
      </div>
    );
  }

  if (error || !owner) {
    return (
      <div className="flex flex-col items-center justify-center text-center p-10">
        <h2 className="text-lg font-semibold">Owner not found</h2>
        <p className="text-muted-foreground mt-2">
          The owner you requested could not be found.
        </p>
      </div>
    );
  }

  return (
    <div className="p-6">
      <OwnerDetailContent owner={owner} onBack={() => router.push("/owners")} />
    </div>
  );
}
