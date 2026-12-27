"use client";

import { useRouter, useSearchParams } from "next/navigation";

import { InvitesAddView } from "@/features/invites";
import { OverlaySheet } from "@/components/shared/overlay/overlay-sheet";

/**
 * Intercepted invitation form client component.
 *
 * Reads ?role= via useSearchParams(), which suspends during prerendering;
 * the page wrapper (page.tsx) provides the Suspense boundary. Opens a sheet
 * over the previous page; Close / Escape / overlay click / Back all call
 * router.back().
 */
export default function InvitesAddOverlayPageClient() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const role = (searchParams.get("role") as
    | "guardian"
    | "teacher"
    | "admin"
    | "owner"
    | null) ?? "teacher";

  return (
    <OverlaySheet
      title="Invite member"
      description="Invite a new member to join your school."
    >
      <InvitesAddView
        exitHref="/invites"
        onExit={() => router.back()}
        defaultRole={role}
      />
    </OverlaySheet>
  );
}
