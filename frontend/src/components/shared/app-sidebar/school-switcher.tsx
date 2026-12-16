"use client"

import { useEffect, useState } from "react"
import { useRouter } from "next/navigation"

import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuShortcut,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import {
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from "@/components/ui/sidebar"
import { ChevronsUpDownIcon, PlusIcon, SchoolIcon } from "lucide-react"
import { Skeleton } from "@/components/ui/skeleton"
import {
  useSchools,
  useSetActiveSchool,
} from "@/features/schools/hooks/use-schools"
import type { School } from "@/features/schools/types/schools"

interface Session {
  authenticated: boolean
  needsOnboarding: boolean
  activeSchoolId?: string
}

async function fetchSession(): Promise<Session> {
  const res = await fetch("/api/auth/session", {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  })
  if (!res.ok) {
    return { authenticated: false, needsOnboarding: false }
  }
  return (await res.json()) as Session
}

export function SchoolSwitcher() {
  const { isMobile } = useSidebar()
  const router = useRouter()
  const { data: schools, isPending: schoolsPending } = useSchools()
  const setActiveSchoolMutation = useSetActiveSchool()
  const [session, setSession] = useState<Session | null>(null)
  const [sessionPending, setSessionPending] = useState(true)

  useEffect(() => {
    let cancelled = false
    fetchSession()
      .then((data) => {
        if (!cancelled) {
          setSession(data)
          setSessionPending(false)
        }
      })
      .catch(() => {
        if (!cancelled) {
          setSessionPending(false)
        }
      })
    return () => {
      cancelled = true
    }
  }, [])

  const loading = schoolsPending || sessionPending
  const activeSchoolId = session?.activeSchoolId
  const activeSchool =
    schools?.find((s) => s.id === activeSchoolId) ?? schools?.[0]

  // Always render — never return null
  if (loading) {
    return (
      <SidebarMenu>
        <SidebarMenuItem>
          <DropdownMenu>
            <DropdownMenuTrigger
              render={
                <SidebarMenuButton
                  size="lg"
                  className="data-open:bg-sidebar-accent data-open:text-sidebar-accent-foreground"
                  disabled
                />
              }
            >
              <div className="flex aspect-square size-8 items-center justify-center rounded-lg bg-sidebar-primary text-sidebar-primary-foreground">
                <Skeleton className="size-5" />
              </div>
              <div className="grid flex-1 text-left text-sm leading-tight">
                <Skeleton className="h-4 w-24" />
                <Skeleton className="h-3 w-16" />
              </div>
            </DropdownMenuTrigger>
            <DropdownMenuContent
              className="w-fit"
              align="start"
              side={isMobile ? "bottom" : "right"}
              sideOffset={4}
            >
              <DropdownMenuGroup>
                <DropdownMenuLabel className="text-xs text-muted-foreground">
                  Schools
                </DropdownMenuLabel>
                {[...Array(3)].map((_, i) => (
                  <DropdownMenuItem
                    key={`skeleton-${i}`}
                    disabled
                    className="gap-2 p-2 cursor-not-allowed"
                  >
                    <div className="flex size-6 items-center justify-center rounded-md border bg-transparent">
                      <Skeleton className="size-4" />
                    </div>
                    <div className="flex flex-col gap-1">
                      <Skeleton className="h-4 w-24" />
                      <Skeleton className="h-3 w-16" />
                    </div>
                    <DropdownMenuShortcut>⌘1</DropdownMenuShortcut>
                  </DropdownMenuItem>
                ))}
              </DropdownMenuGroup>
            </DropdownMenuContent>
          </DropdownMenu>
        </SidebarMenuItem>
      </SidebarMenu>
    )
  }

  // No schools at all — show empty state instead of null
  if (!schools || schools.length === 0) {
    return (
      <SidebarMenu>
        <SidebarMenuItem>
          <DropdownMenu>
            <DropdownMenuTrigger
              render={
                <SidebarMenuButton
                  size="lg"
                  className="data-open:bg-sidebar-accent data-open:text-sidebar-accent-foreground"
                />
              }
            >
              <div className="flex aspect-square size-8 items-center justify-center rounded-lg bg-sidebar-primary text-sidebar-primary-foreground">
                <SchoolIcon className="size-5" />
              </div>
              <div className="grid flex-1 text-left text-sm leading-tight">
                <span className="truncate font-medium">No school</span>
                <span className="truncate text-xs text-muted-foreground">
                  Select a school
                </span>
              </div>
              <ChevronsUpDownIcon className="ml-auto" />
            </DropdownMenuTrigger>
            <DropdownMenuContent
              className="w-fit p-2"
              align="start"
              side={isMobile ? "bottom" : "right"}
              sideOffset={4}
            >
              <DropdownMenuGroup>
                <DropdownMenuLabel className="text-xs text-muted-foreground">
                  Schools
                </DropdownMenuLabel>
                <DropdownMenuItem
                  className="gap-2 p-2 opacity-50"
                  disabled
                >
                  <div className="flex size-6 items-center justify-center rounded-md border bg-transparent">
                    <SchoolIcon className="size-4" />
                  </div>
                  <span className="text-muted-foreground">No schools available</span>
                </DropdownMenuItem>
              </DropdownMenuGroup>
              <DropdownMenuSeparator />
              <DropdownMenuGroup>
                <DropdownMenuItem
                  className="gap-2 p-2"
                  onClick={() => {
                    router.push("/onboarding")
                  }}
                >
                  <div className="flex size-6 items-center justify-center rounded-md border bg-transparent">
                    <PlusIcon className="size-4" />
                  </div>
                  <div className="font-medium">Create your first school</div>
                </DropdownMenuItem>
              </DropdownMenuGroup>
            </DropdownMenuContent>
          </DropdownMenu>
        </SidebarMenuItem>
      </SidebarMenu>
    )
  }

  const isActive = (schoolId: string) => schoolId === activeSchoolId
  const itemClassName = (school: School) =>
    `gap-2 p-2 ${isActive(school.id) ? "bg-sidebar-accent text-sidebar-accent-foreground" : ""}`

  const handleSelectSchool = async (schoolId: string, path: string) => {
    try {
      await setActiveSchoolMutation.mutateAsync(schoolId)
    } catch {
      // If setting active school fails, still navigate
    }
    router.push(path)
  }

  const displaySchool = activeSchool ?? schools[0]

  return (
    <SidebarMenu>
      <SidebarMenuItem>
        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <SidebarMenuButton
                size="lg"
                className="data-open:bg-sidebar-accent data-open:text-sidebar-accent-foreground"
              />
            }
          >
            <div className="flex aspect-square size-8 items-center justify-center rounded-lg bg-sidebar-primary text-sidebar-primary-foreground">
              <SchoolIcon className="size-5" />
            </div>
            <div className="grid flex-1 text-left text-sm leading-tight">
              <span className="truncate font-medium">
                {displaySchool.name}
              </span>
              <span className="truncate text-xs">
                {displaySchool.status}
              </span>
            </div>
            <ChevronsUpDownIcon className="ml-auto" />
          </DropdownMenuTrigger>
          <DropdownMenuContent
            className="w-fit"
            align="start"
            side={isMobile ? "bottom" : "right"}
            sideOffset={4}
          >
            <DropdownMenuGroup>
              <DropdownMenuLabel className="text-xs text-muted-foreground">
                Schools
              </DropdownMenuLabel>
              {schools.map((school) => (
                <DropdownMenuItem
                  key={school.id}
                  onClick={() =>
                    handleSelectSchool(school.id, `/schools/${school.id}`)
                  }
                  className={itemClassName(school)}
                >
                  <div className="flex size-6 items-center justify-center rounded-md border">
                    <SchoolIcon className="size-4" />
                  </div>
                  {school.name}
                  {isActive(school.id) && (
                    <span className="ml-auto text-xs font-medium">
                      Active
                    </span>
                  )}
                  <DropdownMenuShortcut>
                    ⌘{school.name.length % 9 + 1}
                  </DropdownMenuShortcut>
                </DropdownMenuItem>
              ))}
            </DropdownMenuGroup>
            <DropdownMenuSeparator />
            <DropdownMenuGroup>
              <DropdownMenuItem
                className="gap-2 p-2"
                onClick={() => {
                  router.push("/onboarding")
                }}
              >
                <div className="flex size-6 items-center justify-center rounded-md border bg-transparent">
                  <PlusIcon className="size-4" />
                </div>
                <div className="font-medium text-muted-foreground">
                  Add school
                </div>
              </DropdownMenuItem>
            </DropdownMenuGroup>
          </DropdownMenuContent>
        </DropdownMenu>
      </SidebarMenuItem>
    </SidebarMenu>
  )
}
