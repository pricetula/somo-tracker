"use client";

import { usePathname } from "next/navigation";
import { useParent } from "@/features/parents/hooks/use-parents";
import { ParentDetailContent } from "@/features/parents/components/parent-detail-content";

export default function ParentDetailPage() {
  const pathname = usePathname();
  const id = pathname.split("/").pop() as string;
  const { data: parent, isLoading, error } = useParent(id);

  if (isLoading) {
    return (
      <div className="flex h-full items-center justify-center">
        Loading parent details…
      </div>
    );
  }

  if (error || !parent) {
    return (
      <div className="flex flex-col items-center justify-center text-center p-10">
        <h2 className="text-lg font-semibold">Parent not found</h2>
        <p className="text-muted-foreground mt-2">
          The parent you requested could not be found.
        </p>
      </div>
    );
  }

  return (
    <div className="p-6">
      <ParentDetailContent parent={parent} />
    </div>
  );
}
