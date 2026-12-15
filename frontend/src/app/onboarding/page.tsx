import { redirect } from "next/navigation";

import OnboardingForm from "@/features/auth/components/onboarding-form";
import { getSession } from "@/lib/auth";

export const dynamic = "force-dynamic";

/**
 * Onboarding page server component.
 *
 * Redirects to /login if no session, or to / if onboarding is not needed.
 * Delegates rendering to OnboardingForm. The backend upgrades the temporary
 * session to full on success; the frontend then redirects to /.
 */
export default async function OnboardingPage() {
  const session = await getSession();
  if (!session.authenticated) {
    redirect("/login");
  }

  if (!session.needsOnboarding) {
    redirect("/");
  }

  return <OnboardingForm />;
}