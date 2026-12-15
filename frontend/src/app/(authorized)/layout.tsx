import { redirect } from "next/navigation";

import { getSession } from "@/lib/auth";
import { Sidebar } from "@/components/sidebar";

/**
 * Authorized layout — wraps all pages that require an authenticated session.
 *
 * Guards access by validating the session server-side via /api/v1/auth/session.
 * - Unauthenticated users are redirected to /login.
 * - Authenticated users who still need onboarding are redirected to /onboarding.
 *
 * Route group `(authorized)` does not affect URL paths, so pages inside
 * are served at /, /schools, /academic-years, etc.
 */
export default async function AuthorizedLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  const session = await getSession();

  if (!session.authenticated) {
    redirect("/login");
  }

  if (session.needsOnboarding) {
    redirect("/onboarding");
  }

  return (
    <div className="flex h-screen bg-background">
      <Sidebar />
      <main className="flex-1 overflow-hidden bg-background">
        {children}
      </main>
    </div>
  );
}
