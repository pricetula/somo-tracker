"use client";

import { Suspense } from "react";
import { InvitesTable } from "@/features/invites/components/invites-table";

export default function InvitationsListPage() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
        <div>
          <h1 className="font-semibold">Invitations</h1>
          <p>Manage school invitations for your organization.</p>
        </div>
      </div>

      <Suspense fallback={<div className="h-[400px] flex items-center justify-center text-muted-foreground">Loading invitations…</div>}>
        <InvitesTable />
      </Suspense>
    </div>
  );
}
