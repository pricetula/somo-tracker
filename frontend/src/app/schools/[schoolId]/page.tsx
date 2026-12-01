"use client";

import { SchoolConfigPage } from "@/features/schools/components/school-config-page";

export default function SchoolConfigPageRoute({ params }: { params: { schoolId?: string } }) {
  return <SchoolConfigPage schoolId={params.schoolId} />;
}
