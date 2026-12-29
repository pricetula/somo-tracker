import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { ownerOptions } from "../api/owner.queries";

export function useOwners() {
  return useQuery(ownerOptions().list());
}

export function useOwner(id: string) {
  return useQuery(ownerOptions().detail(id));
}
