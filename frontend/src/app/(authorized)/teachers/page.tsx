"use client";

import { Suspense } from "react";
import Link from "next/link";
import { Button } from "@/components/ui/button";
import { UsersTable } from "@/features/users/components/users-table";

export default function TeachersPage() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
        <div>
          <h1 className="font-semibold">Teachers</h1>
          <p className="text-muted-foreground">
            Teachers can create assessments, enter results, and mark
            attendance.
          </p>
        </div>
        <div className="flex flex-col sm:flex-row gap-2">
          <Link href="/users">
            <Button variant="outline">All users</Button>
          </Link>
          <Link href="/users/add">
            <Button variant="outline">Add user</Button>
          </Link>
        </div>
      </div>

      <Suspense fallback={<div className="h-[400px] flex items-center justify-center text-muted-foreground">Loading teachers…</div>}>
        <UsersTable roleFilter="teacher" />
      </Suspense>
    </div>
  );
}
