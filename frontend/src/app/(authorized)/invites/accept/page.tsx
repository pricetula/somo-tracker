"use client";

import { Suspense } from "react";
import { InvitesAcceptPageClient } from "./invites-accept-client";

/**
 * Accept invite page.
 *
 * Wrapped in Suspense because useSearchParams() suspends during prerendering
 * in Next.js 16. Without this boundary the build fails with:
 * "useSearchParams() should be wrapped in a suspense boundary".
 */
export default function InvitesAcceptPage() {
  return (
    <Suspense fallback={null}>
      <InvitesAcceptPageClient />
    </Suspense>
  );
}
