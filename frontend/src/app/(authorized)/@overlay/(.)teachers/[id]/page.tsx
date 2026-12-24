"use client";

import { useRouter } from "next/navigation";
import { usePathname } from "next/navigation";
import { useTeacher } from "@/features/teachers/hooks/use-teachers";
import { TeacherDetailSheet } from "@/features/teachers/components/teacher-detail-sheet";

export default function TeacherDetailOverlayPage() {
  const router = useRouter();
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
    <TeacherDetailSheet
      teacher={teacher}
      onClose={() => router.push("/teachers")}
    />
  );
}
