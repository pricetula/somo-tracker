import { Suspense } from "react";
import InvitesAddOverlayPageClient from "./invites-add-overlay-client";

/**
 * Intercepted invitation form overlay.
 *
 * Renders ?role= form inside a sheet over the still-mounted previous page.
 * Wrapped in Suspense because useSearchParams() suspends during prerendering.
 */
export default function InvitesAddOverlayPage() {
  return (
    <Suspense fallback={null}>
      <InvitesAddOverlayPageClient />
    </Suspense>
  );
}
