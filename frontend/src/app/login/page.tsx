import { redirect } from "next/navigation";

import LoginForm from "@/features/auth/components/login-form";
import { getSession } from "@/lib/auth";

export const dynamic = "force-dynamic";

/**
 * Login page server component.
 *
 * Redirects to / if the user already has a valid session.
 * Turnstile site key is hardcoded in the Turnstile component itself.
 */
export default async function LoginPage() {
  const session = await getSession();
  if (session.authenticated) {
    redirect("/");
  }

  return <LoginForm />;
}