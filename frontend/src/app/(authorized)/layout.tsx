/**
 * Authorized layout — shell for all post-auth pages.
 *
 * Auth/redirect gating is handled entirely by proxy.ts middleware
 * (cookie presence check). This layout only renders the shell;
 * it does NOT perform any redirects or session validation.
 */
import { AuthorizedLayout } from "@/components/shared/authorized-layout";

export default function Layout({
  children,
  overlay,
}: Readonly<{
  children: React.ReactNode;
  overlay: React.ReactNode;
}>) {
  return (
    <AuthorizedLayout overlay={overlay}>
      {children}
    </AuthorizedLayout>
  );
}
