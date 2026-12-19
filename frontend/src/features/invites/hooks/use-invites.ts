import { useMutation, useQueryClient } from "@tanstack/react-query";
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
  return useMutation({
    mutationFn: (input: { token: string }) => acceptInvite(input),
  });
}
