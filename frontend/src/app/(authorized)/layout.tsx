import { redirect } from "next/navigation";

import { getAuthUser } from "@/lib/auth";
import { Sidebar } from "@/components/sidebar";

/**
 * Authorized layout — wraps all pages that require an authenticated session.
 *
 * Guards access by validating the session server-side via /api/v1/me.
 * Unauthenticated users are redirected to /login. Already-authorized users
 * hit the sidebar shell with the requested page rendered in the main area.
 *
 * Route group `(authorized)` does not affect URL paths, so pages inside
 * are served at /, /schools, /academic-years, etc.
 */
export default async function AuthorizedLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  const user = await getAuthUser();

  if (!user) {
    redirect("/login");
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
