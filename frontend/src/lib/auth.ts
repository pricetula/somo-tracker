import { cache } from 'react'
import { apiRequest } from './api-client'

export interface Session {
  authenticated: boolean
  needsOnboarding: boolean
  activeSchoolId?: string
}

/**
 * getSession validates the session against the backend /api/v1/auth/session
 * and returns the session status.
 *
 * Results are deduplicated within a single render pass via React cache(),
 * so calling this from both the layout and a page only hits the backend once.
 */
export const getSession = cache(async (): Promise<Session> => {
  try {
    const res = await apiRequest('/api/v1/auth/session')
    if (!res.ok) {
      return { authenticated: false, needsOnboarding: false }
    }

    const data = await res.json()
    return {
      authenticated: data.authenticated ?? false,
      needsOnboarding: data.needs_onboarding ?? false,
      activeSchoolId: data.active_school_id ?? undefined,
    }
  } catch {
    return { authenticated: false, needsOnboarding: false }
  }
})

/**
 * getAuthUser validates the session against the backend /api/v1/auth/session
 * and returns the user or null. Kept for backward compatibility; prefer
 * getSession() for auth checks.
 *
 * Results are deduplicated within a single render pass via React cache(),
 * so calling this from both the layout and a page only hits the backend once.
 */
export const getAuthUser = cache(async (): Promise<{ authenticated: boolean; needsOnboarding: boolean; activeSchoolId?: string } | null> => {
  try {
    const res = await apiRequest('/api/v1/auth/session')
    if (!res.ok) return null

    const data = await res.json()
    return {
      authenticated: data.authenticated ?? false,
      needsOnboarding: data.needs_onboarding ?? false,
      activeSchoolId: data.active_school_id ?? undefined,
    }
  } catch {
    return null
  }
})
