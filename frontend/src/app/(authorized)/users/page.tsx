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
            Manage users in your organization. View all roles or filter by a
            specific role using the links below.
          </p>
        </div>
        <div className="flex flex-col sm:flex-row gap-2">
          <Link href="/users/add">
            <Button variant="outline">Add user</Button>
          </Link>
        </div>
      </div>

      <div className="flex flex-col sm:flex-row gap-2 mb-4">
        <Link
          href="/users"
          className="px-3 py-1.5 text-xs font-medium rounded-md border border-input bg-background hover:bg-muted transition-colors"
        >
          All
        </Link>
        <Link
          href="/teachers"
          className="px-3 py-1.5 text-xs font-medium rounded-md border border-input bg-background hover:bg-muted transition-colors"
        >
          Teachers
        </Link>
        <Link
          href="/admins"
          className="px-3 py-1.5 text-xs font-medium rounded-md border border-input bg-background hover:bg-muted transition-colors"
        >
          Admins
        </Link>
        <Link
          href="/owners"
          className="px-3 py-1.5 text-xs font-medium rounded-md border border-input bg-background hover:bg-muted transition-colors"
        >
          Owners
        </Link>
        <Link
          href="/viewers"
          className="px-3 py-1.5 text-xs font-medium rounded-md border border-input bg-background hover:bg-muted transition-colors"
        >
          Viewers
        </Link>
      </div>

      <Suspense fallback={<div className="h-[400px] flex items-center justify-center text-muted-foreground">Loading users…</div>}>
        <UsersTable />
      </Suspense>
    </div>
  );
}
