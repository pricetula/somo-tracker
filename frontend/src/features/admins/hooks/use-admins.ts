import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { adminOptions } from "../api/admin.queries";

export function useAdmins() {
  return useQuery(adminOptions().list());
}

export function useAdmin(id: string) {
  return useQuery(adminOptions().detail(id));
}
