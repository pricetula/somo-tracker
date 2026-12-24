"use client";

import { useRouter } from "next/navigation";
import { usePathname } from "next/navigation";
import { useOwner } from "@/features/owners/hooks/use-owners";
import { OwnerDetailSheet } from "@/features/owners/components/owner-detail-sheet";

export default function OwnerDetailOverlayPage() {
  const router = useRouter();
  const pathname = usePathname();
  const id = pathname.split("/").pop() as string;
  const { data: owner, isLoading, error } = useOwner(id);

  if (isLoading) {
    return null;
  }

  if (error || !owner) {
    return null;
  }

  return (
    <OwnerDetailSheet
      owner={owner}
      onClose={() => router.push("/owners")}
    />
  );
}
