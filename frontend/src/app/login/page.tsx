import { redirect } from "next/navigation";

import LoginForm from "@/features/auth/components/login-form";
import { getAuthUser } from "@/lib/auth";

export const dynamic = "force-dynamic";

/**
 * Login page server component.
 *
 * Redirects to / if the user already has a valid session.
 * Turnstile site key is hardcoded in the Turnstile component itself.
 */
export default async function LoginPage() {
  const user = await getAuthUser();
  if (user) {
    redirect("/");
  }

  return <LoginForm />;
}
