import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useToast } from "@/components/ui/use-toast";
import { createInvite, acceptInvite, type CreateInviteInput } from "../api/invites.api";
import { inviteKeys } from "../api/invites.keys";

export function useCreateInvite() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: CreateInviteInput) => createInvite(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: inviteKeys.list() });
    },
  });
}

export function useAcceptInvite() {
  const router = useRouter();
  const { toast } = useToast();

  return useMutation({
    mutationFn: (input: { token: string }) => acceptInvite(input),
    onSuccess: (data) => {
      toast({
        title: "Invite accepted",
        description: "You have joined the school.",
      });
      if (data.school_id) {
        router.push(`/schools/${data.school_id}`);
      } else {
        router.push("/");
      }
    },
    onError: (err) => {
      toast({
        title: "Failed to accept invite",
        description: err instanceof Error ? err.message : undefined,
        variant: "destructive",
      });
    },
  });
}
