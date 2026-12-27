"use client";

import { usePathname } from "next/navigation";
import { useTeacher } from "@/features/teachers/hooks/use-teachers";
import { TeacherDetailContent } from "@/features/teachers/components/teacher-detail-content";
import { OverlaySheet } from "@/components/shared/overlay/overlay-sheet";

export default function TeacherDetailOverlayPage() {
  const pathname = usePathname();
  const id = pathname.split("/").pop() as string;
  const { data: teacher, isLoading, error } = useTeacher(id);

  if (isLoading) {
    return null;
  }

  if (error || !teacher) {
    return null;
  }

  return (
    <OverlaySheet title={teacher.full_name} description={teacher.employee_number}>
      <TeacherDetailContent teacher={teacher} />
    </OverlaySheet>
  );
}
