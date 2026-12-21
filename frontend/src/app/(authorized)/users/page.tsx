"use client";

import { Suspense } from "react";
import Link from "next/link";
import { Button } from "@/components/ui/button";
import { UsersTable } from "@/features/users/components/users-table";

export default function UsersListPage() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
        <div>
          <h1 className="font-semibold">Users</h1>
          <p className="text-muted-foreground">
            Manage users in your organization. Admins, teachers, viewers, and
            owners are listed here.
          </p>
        </div>
        <Link href="/users/add">
          <Button variant="outline">Add user</Button>
        </Link>
      </div>

      <Suspense fallback={<div className="h-[400px] flex items-center justify-center text-muted-foreground">Loading users…</div>}>
        <UsersTable />
      </Suspense>
    </div>
  );
}
