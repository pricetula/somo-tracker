"use client";

import { usePathname } from "next/navigation";
import { useOwner } from "@/features/owners/hooks/use-owners";
import { OwnerDetailContent } from "@/features/owners/components/owner-detail-content";
import { OverlaySheet } from "@/components/shared/overlay/overlay-sheet";

export default function OwnerDetailOverlayPage() {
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
    <OverlaySheet title={owner.name} description={owner.email}>
      <OwnerDetailContent owner={owner} />
    </OverlaySheet>
  );
}
