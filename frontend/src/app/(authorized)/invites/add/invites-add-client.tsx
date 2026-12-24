"use client";

import { useRouter, useSearchParams } from "next/navigation";

import { InvitesAddView } from "@/features/invites";

/**
 * Full-page invitation form (hard refresh / direct visit).
 *
 * Reads ?role= via useSearchParams(), which suspends during prerendering;
 * the page wrapper (page.tsx) provides the Suspense boundary. Renders the
 * form directly with no overlay.
 */
export default function InvitesAddPageClient() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const role = (searchParams.get("role") as
    | "guardian"
    | "teacher"
    | "admin"
    | "owner"
    | null) ?? "teacher";

  return (
    <div className="space-y-6">
      <header className="space-y-1">
        <h1 className="text-2xl font-semibold">Invite member</h1>
        <p className="text-muted-foreground">
          Invite a new member to join your school.
        </p>
      </header>
      <InvitesAddView exitHref="/invites" defaultRole={role} />
    </div>
  );
}
