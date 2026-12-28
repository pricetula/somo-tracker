'use client'

import { useRouter } from 'next/navigation'

import { Button } from '@/components/ui/button'

export function LogoutButton() {
  const router = useRouter()

  const handleLogout = async () => {
    try {
      const res = await fetch('/api/auth/logout', {
        method: 'POST',
        credentials: 'include',
      })

      if (!res.ok) {
        // The backend clears the session server-side regardless of whether the
        // session was expired or missing, but a non-2xx response should never
        // leave the user stuck on the current page. Navigate to login anyway.
        const body = await res.text().catch(() => '')
        console.error('logout request failed', res.status, body)
      }
    } catch (err) {
      // Network or other failure — still proceed to log the client out.
      console.error('logout request error', err)
    }

    router.push('/login')
  }

  return (
    <Button
      onClick={handleLogout}
      variant="outline"
    >
      Logout
    </Button>
  )
}
