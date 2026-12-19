"use client";

import { InvitesAddView } from "@/features/invites";

export default function InvitesAddPage() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
        <div>
          <h1 className="font-semibold">Invite member</h1>
          <p>Invite a new member to join your school.</p>
        </div>
      </div>

      <InvitesAddView exitHref="/invites" />
    </div>
  );
}
