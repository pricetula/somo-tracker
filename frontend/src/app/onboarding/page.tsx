import { redirect } from "next/navigation";

import OnboardingForm from "@/features/auth/components/onboarding-form";
import { getAuthUser } from "@/lib/auth";

export const dynamic = "force-dynamic";

/**
 * Onboarding page server component.
 *
 * Redirects to / if the user has no session or already completed onboarding.
 * Delegates rendering to OnboardingForm. The backend upgrades the temporary
 * session to full on success; the frontend then redirects to /.
 */
export default async function OnboardingPage() {
  const user = await getAuthUser();
  if (!user) {
    redirect("/login");
  }

  return <OnboardingForm />;
}
