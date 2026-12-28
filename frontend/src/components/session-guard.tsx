'use client'

import { useEffect } from 'react'

/**
 * SessionGuard intercepts all client-side fetch calls and handles 401
 * (session expired or revoked) by:
 *
 * 1. Calling POST /api/auth/logout so the backend clears the HttpOnly
 *    session cookie via Set-Cookie (document.cookie cannot clear it).
 * 2. Clearing document cookies best-effort.
 * 3. Redirecting to /login via window.location.href (full reload so the
 *    proxy middleware sees no session cookie and lets /login through).
 *
 * This prevents users from being stuck on authorized pages when their
 * session expires, with no way to log out.
 */
export function SessionGuard() {
  useEffect(() => {
    const originalFetch = window.fetch.bind(window)

    window.fetch = async (
      ...args: Parameters<typeof fetch>
    ): Promise<Response> => {
      const res = await originalFetch(...args)

      if (res.status === 401) {
        // Call logout so the backend's Set-Cookie clears the HttpOnly
        // session cookie. Use originalFetch to avoid recursion through
        // this interceptor. Ignore errors — redirect regardless.
        try {
          await originalFetch('/api/auth/logout', {
            method: 'POST',
            credentials: 'include',
          })
        } catch {
          // Ignore — proceed to redirect anyway
        }

        document.cookie = 'session=; Max-Age=-1; Path=/'
        document.cookie = 'needs_onboarding=; Max-Age=-1; Path=/'

        // Full-page reload so the proxy middleware re-evaluates cookie
        // presence on the next navigation (the HttpOnly cookie is now gone).
        // eslint-disable-next-line @next/next/no-location-assign-relative-destination
        window.location.href = '/login'
      }

      return res
    }

    return () => {
      window.fetch = originalFetch
    }
  }, [])

  return null
}
