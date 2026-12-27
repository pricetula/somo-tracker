"use client";

import { usePathname } from "next/navigation";
import { useAdmin } from "@/features/admins/hooks/use-admins";
import { AdminDetailContent } from "@/features/admins/components/admin-detail-content";

export default function AdminDetailPage() {
  const pathname = usePathname();
  const id = pathname.split("/").pop() as string;
  const { data: admin, isLoading, error } = useAdmin(id);

  if (isLoading) {
    return (
      <div className="flex h-full items-center justify-center">
        Loading admin details…
      </div>
    );
  }

  if (error || !admin) {
    return (
      <div className="flex flex-col items-center justify-center text-center p-10">
        <h2 className="text-lg font-semibold">Admin not found</h2>
        <p className="text-muted-foreground mt-2">
          The admin you requested could not be found.
        </p>
      </div>
    );
  }

  return (
    <div className="p-6">
      <AdminDetailContent admin={admin} />
    </div>
  );
}
