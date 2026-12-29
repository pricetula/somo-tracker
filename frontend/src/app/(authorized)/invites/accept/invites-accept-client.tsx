"use client";

import { useEffect, useRef } from "react";
import { useSearchParams } from "next/navigation";
import { useAcceptInvite } from "@/features/invites";

export function InvitesAcceptPageClient() {
  const searchParams = useSearchParams();
  const acceptInvite = useAcceptInvite();
  const fired = useRef(false);

  const token = searchParams.get("token");

  // Fire the accept mutation once when a token is present. The hook's
  // onSuccess/onError callbacks handle the toast and redirect.
  useEffect(() => {
    if (!token || fired.current || acceptInvite.isPending || acceptInvite.isSuccess || acceptInvite.isError) {
      return;
    }
    fired.current = true;
    acceptInvite.mutate({ token });
  }, [token, acceptInvite]);

  if (!token) {
    return (
      <div className="space-y-6">
        <h1 className="font-semibold">Accept invite</h1>
        <p className="text-destructive">No invite token provided.</p>
      </div>
    );
  }

  if (acceptInvite.isPending) {
    return (
      <div className="flex h-[400px] items-center justify-center">
        <div className="space-y-2">
          <p>Accepting invite…</p>
        </div>
      </div>
    );
  }

  if (acceptInvite.error) {
    return (
      <div className="space-y-6">
        <h1 className="font-semibold">Accept invite</h1>
        <p className="text-destructive">{acceptInvite.error.message}</p>
      </div>
    );
  }

  return null;
}
