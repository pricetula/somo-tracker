"use client";

import { useEffect, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { useAcceptInvite } from "@/features/invites";
import { useToast } from "@/components/ui/use-toast";

export default function InvitesAcceptPage() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { toast } = useToast();
  const acceptInvite = useAcceptInvite();
  const [isAccepting, setIsAccepting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const token = searchParams.get("token");

  useEffect(() => {
    if (!token || isAccepting || acceptInvite.isPending) {
      return;
    }

    setIsAccepting(true);
    acceptInvite
      .mutateAsync({ token })
      .then((data) => {
        toast({ title: "Invite accepted", description: "You have joined the school." });
        setIsAccepting(false);
        // Redirect to the school dashboard using the school_id from the response
        if (data.school_id) {
          router.push(`/schools/${data.school_id}`);
        } else {
          router.push("/");
        }
      })
      .catch((err) => {
        setIsAccepting(false);
        setError(err instanceof Error ? err.message : "Failed to accept invite");
      });
  }, [token, isAccepting, acceptInvite.isPending, acceptInvite.mutateAsync, router, toast]);

  if (!token) {
    return (
      <div className="space-y-6">
        <h1 className="font-semibold">Accept invite</h1>
        <p className="text-destructive">No invite token provided.</p>
      </div>
    );
  }

  if (isAccepting || acceptInvite.isPending) {
    return (
      <div className="flex h-[400px] items-center justify-center">
        <div className="space-y-2">
          <p>Accepting invite…</p>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="space-y-6">
        <h1 className="font-semibold">Accept invite</h1>
        <p className="text-destructive">{error}</p>
      </div>
    );
  }

  return null;
}
