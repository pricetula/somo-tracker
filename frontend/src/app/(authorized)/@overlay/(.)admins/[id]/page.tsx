"use client";

import { usePathname } from "next/navigation";
import { useAdmin } from "@/features/admins/hooks/use-admins";
import { AdminDetailContent } from "@/features/admins/components/admin-detail-content";
import { OverlaySheet } from "@/components/shared/overlay/overlay-sheet";

export default function AdminDetailOverlayPage() {
  const pathname = usePathname();
  const id = pathname.split("/").pop() as string;
  const { data: admin, isLoading, error } = useAdmin(id);

  if (isLoading) {
    return null;
  }

  if (error || !admin) {
    return null;
  }

  return (
    <OverlaySheet title={admin.name} description={admin.email}>
      <AdminDetailContent admin={admin} />
    </OverlaySheet>
  );
}
