"use client"

import * as React from "react"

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
import { useSchool, useSchools } from "@/features/schools/hooks/use-schools"
import type { School } from "@/features/schools/types/schools"

export function SchoolSwitcher() {
  const { isMobile } = useSidebar()
  const { data: schools, isPending: schoolsPending } = useSchools()
  const { data: schoolConfig, isPending: schoolPending } = useSchool()

  const loading = schoolsPending || schoolPending

  const activeSchoolId = schoolConfig?.school?.id
  const active = schools?.find((s) => s.id === activeSchoolId) ?? schools?.[0]

  if (!active || !schools || schools.length === 0) {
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
    return null
  }

  return (
    <SidebarMenu>
      <SidebarMenuItem>
        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <SidebarMenuButton
                size="lg"
                className="data-open:bg-sidebar-accent data-open:text-sidebar-accent-foreground"
                disabled={loading}
              />
            }
          >
            <div className="flex aspect-square size-8 items-center justify-center rounded-lg bg-sidebar-primary text-sidebar-primary-foreground">
              {loading ? (
                <Skeleton className="size-5" />
              ) : (
                <SchoolIcon className="size-5" />
              )}
            </div>
            <div className="grid flex-1 text-left text-sm leading-tight">
              <span className="truncate font-medium">{loading ? <Skeleton className="h-4 w-24" /> : active.name}</span>
              <span className="truncate text-xs">{loading ? <Skeleton className="h-3 w-16" /> : active.status}</span>
            </div>
            {loading ? null : <ChevronsUpDownIcon className="ml-auto" />}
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
              {loading
                ? [...Array(3)].map((_, i) => (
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
                  ))
                : schools.map((school) => (
                    <DropdownMenuItem
                      key={school.id}
                      onClick={() => {
                        // eslint-disable-next-line @next/next/no-location-assign-relative-destination
                        window.location.href = `/schools/${school.id}`
                      }}
                      className="gap-2 p-2"
                    >
                      <div className="flex size-6 items-center justify-center rounded-md border">
                        <SchoolIcon className="size-4" />
                      </div>
                      {school.name}
                      <DropdownMenuShortcut>⌘{school.name.length % 9 + 1}</DropdownMenuShortcut>
                    </DropdownMenuItem>
                  ))}
            </DropdownMenuGroup>
            {!loading && (
              <DropdownMenuSeparator />
            )}
            {!loading && (
              <DropdownMenuGroup>
                <DropdownMenuItem className="gap-2 p-2">
                  <div className="flex size-6 items-center justify-center rounded-md border bg-transparent">
                    <PlusIcon className="size-4" />
                  </div>
                  <div className="font-medium text-muted-foreground">
                    Add school
                  </div>
                </DropdownMenuItem>
              </DropdownMenuGroup>
            )}
          </DropdownMenuContent>
        </DropdownMenu>
      </SidebarMenuItem>
    </SidebarMenu>
  )
}
