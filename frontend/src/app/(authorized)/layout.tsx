/**
 * Authorized layout — shell for all post-auth pages.
 *
 * Auth/redirect gating is handled entirely by proxy.ts middleware
 * (cookie presence check). This layout only renders the shell;
 * it does NOT perform any redirects or session validation.
 */
export default function AuthorizedLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <main className="flex-1 overflow-hidden bg-background">
      {children}
    </main>
  );
}
