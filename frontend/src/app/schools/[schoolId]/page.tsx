"use client";

import { SchoolConfigPage } from "@/features/schools/components/school-config-page";
import { notFound } from "next/navigation";

export default function SchoolConfigPageRoute({ params }: { params: { schoolId: string } }) {
  if (!params.schoolId) {
    notFound();
  }

  return <SchoolConfigPage schoolId={params.schoolId} />;
}
