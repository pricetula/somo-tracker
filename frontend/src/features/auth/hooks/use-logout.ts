"use client";

import { useMutation } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { authKeys } from "../api/auth.keys";

/**
 * useLogout calls POST /api/auth/logout and redirects to /login on
 * settlement (success or error). Encapsulates the logout side effect so it
 * is implemented in one place instead of duplicated across components.
 */
export function useLogout() {
  const router = useRouter();

  return useMutation({
    mutationKey: authKeys.logout(),
    mutationFn: () =>
      fetch("/api/auth/logout", {
        method: "POST",
        credentials: "include",
      }),
    onSuccess: () => {
      router.push("/login");
    },
    onError: () => {
      router.push("/login");
    },
  });
}
