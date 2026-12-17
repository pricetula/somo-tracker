import { useQuery } from "@tanstack/react-query";
import { getCurrentUser } from "../api/auth.api";
import { authKeys } from "../api/auth.keys";
import type { User } from "../types";

/**
 * useCurrentUser fetches the authenticated user's profile details via
 * GET /api/auth/me. Returns null when the user is not authenticated.
 *
 * Results are cached by TanStack Query and refetched on window focus.
 */
export function useCurrentUser() {
  return useQuery<User | null, Error>({
    queryKey: authKeys.me(),
    queryFn: getCurrentUser,
    staleTime: 5 * 60 * 1000, // 5 minutes
  });
}
