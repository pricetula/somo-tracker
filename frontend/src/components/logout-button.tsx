'use client'

import { useRouter } from 'next/navigation'

import { Button } from '@/components/ui/button'

export function LogoutButton() {
  const router = useRouter()

  const handleLogout = async () => {
    const res = await fetch('/api/auth/logout', {
      method: 'POST',
      credentials: 'include',
    })

    if (res.ok) {
      router.push('/login')
    }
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
