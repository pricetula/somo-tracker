import { useQuery } from "@tanstack/react-query";
import { getSession } from "../api/auth.api";
import { authKeys } from "../api/auth.keys";
import type { Session } from "@/lib/auth";

/**
 * useSession fetches the current session via the BFF proxy route
 * /api/auth/session. Returns the session data including whether the user
 * is authenticated and the active school ID.
 *
 * Results are cached by TanStack Query and refetched on window focus.
 */
export function useSession() {
  return useQuery<Session, Error>({
    queryKey: authKeys.session(),
    queryFn: getSession,
    staleTime: 5 * 60 * 1000,
  });
}
