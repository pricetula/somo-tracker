"use client";

import { useRouter } from "next/navigation";
import { usePathname } from "next/navigation";
import { useAdmin } from "@/features/admins/hooks/use-admins";
import { AdminDetailSheet } from "@/features/admins/components/admin-detail-sheet";

export default function AdminDetailOverlayPage() {
  const router = useRouter();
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
    <AdminDetailSheet
      admin={admin}
      onClose={() => router.push("/admins")}
    />
  );
}
