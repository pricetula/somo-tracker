"use client";

import { use } from "react";

import { SchoolConfigPage } from "@/features/schools/components/school-config-page";

export default async function SchoolConfigPageRoute({
  params,
}: Readonly<{
  params: Promise<{ schoolId?: string }>;
}>) {
  const { schoolId } = await use(params);
  return <SchoolConfigPage schoolId={schoolId} />;
}
