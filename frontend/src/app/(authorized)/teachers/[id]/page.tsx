"use client";

import { usePathname } from "next/navigation";
import { useTeacher } from "@/features/teachers/hooks/use-teachers";
import { TeacherDetailContent } from "@/features/teachers/components/teacher-detail-content";

export default function TeacherDetailPage() {
  const pathname = usePathname();
  const id = pathname.split("/").pop() as string;
  const { data: teacher, isLoading, error } = useTeacher(id);

  if (isLoading) {
    return (
      <div className="flex h-full items-center justify-center">
        Loading teacher details…
      </div>
    );
  }

  if (error || !teacher) {
    return (
      <div className="flex flex-col items-center justify-center text-center p-10">
        <h2 className="text-lg font-semibold">Teacher not found</h2>
        <p className="text-muted-foreground mt-2">
          The teacher you requested could not be found.
        </p>
      </div>
    );
  }

  return (
    <div className="p-6">
      <TeacherDetailContent teacher={teacher} />
    </div>
  );
}
