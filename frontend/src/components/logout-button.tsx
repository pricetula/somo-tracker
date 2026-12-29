'use client'

import { Button } from '@/components/ui/button'
import { useLogout } from '@/features/auth'

export function LogoutButton() {
  const logout = useLogout()

  return (
    <Button
      onClick={() => logout.mutate()}
      variant="outline"
      disabled={logout.isPending}
    >
      {logout.isPending ? "Logging out…" : "Logout"}
    </Button>
  )
}
