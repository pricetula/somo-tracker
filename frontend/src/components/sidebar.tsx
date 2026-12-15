"use client"

import * as React from "react"
import { usePathname, useRouter } from "next/navigation"
import { cn } from "cn"
import {
  LayoutDashboard,
  School,
  Building2,
  Users,
  Settings,
  LogOut,
  Menu,
  X,
  ChevronRight,
  Search,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  Avatar,
  AvatarImage,
  AvatarFallback,
} from "@/components/ui/avatar"
import { Badge } from "@/components/ui/badge"
import { Separator } from "@/components/ui/separator"
import { ScrollArea, ScrollAreaContent } from "@/components/ui/scroll-area"
import { Input } from "@/components/ui/input"

interface SidebarItem {
  title: string
  url: string
  icon: React.ElementType
  badge?: string
}

const navigation: SidebarItem[] = [
  {
    title: "Dashboard",
    url: "/",
    icon: LayoutDashboard,
  },
  {
    title: "Schools",
    url: "/schools",
    icon: Building2,
    badge: "2",
  },
  {
    title: "Academic Years",
    url: "/academic-years",
    icon: School,
  },
]

const management: SidebarItem[] = [
  {
    title: "Users",
    url: "/users",
    icon: Users,
  },
  {
    title: "Settings",
    url: "/settings",
    icon: Settings,
  },
]

export function Sidebar() {
  const pathname = usePathname()
  const router = useRouter()
  const [collapsed, setCollapsed] = React.useState(false)
  const [mobileMenuOpen, setMobileMenuOpen] = React.useState(false)

  return (
    <div className="flex">
      {/* Mobile sidebar button */}
      <button
        className="lg:hidden inline-flex items-center justify-center p-2 text-muted-foreground hover:text-foreground hover:bg-accent rounded-md"
        onClick={() => setMobileMenuOpen(true)}
        aria-label="Open sidebar"
      >
        <Menu className="h-4 w-4" />
      </button>

      {/* Desktop sidebar */}
      <aside
        className={cn(
          "relative z-20 h-screen flex flex-col border-r bg-sidebar text-sidebar-foreground",
          collapsed
            ? "w-[3.5rem] transition-all"
            : "w-[16rem] transition-all"
        )}
      >
        <div className="flex items-center justify-between px-4 h-12 bg-sidebar border-b border-sidebar-border">
          {collapsed ? (
            <div className="h-6 w-6 rounded-full bg-sidebar-primary flex items-center justify-center text-sidebar-primary-foreground font-bold">
              S
            </div>
          ) : (
            <div className="flex items-center gap-2">
              <div className="h-6 w-6 rounded-full bg-sidebar-primary flex items-center justify-center text-sidebar-primary-foreground font-bold">
                S
              </div>
              <span className="font-semibold text-sm tracking-tight">SomoTracker</span>
            </div>
          )}
          <button
            onClick={() => setCollapsed(!collapsed)}
            className="p-1 text-sidebar-foreground hover:bg-sidebar-accent rounded-md"
            aria-label={collapsed ? "Expand sidebar" : "Collapse sidebar"}
          >
            {collapsed ? (
              <ChevronRight className="h-4 w-4" />
            ) : (
              <X className="h-4 w-4" />
            )}
          </button>
        </div>

        <div className="flex-1 overflow-y-auto">
          <div className="px-2 pt-2 pb-4">
            {collapsed ? null : (
              <div className="mb-4 px-3">
                <Input
                  placeholder="Search…"
                  className="h-8 text-xs"
                  disabled
                />
              </div>
            )}
          </div>

          <ScrollArea className="h-full">
            <ScrollAreaContent className="px-2 py-2">
              {/* Navigation */}
              {collapsed ? null : (
                <SectionTitle>Navigation</SectionTitle>
              )}
              <NavigationGroup
                collapsed={collapsed}
                items={navigation}
                pathname={pathname}
                router={router}
              />

              <Separator className="my-2" />

              {/* Management */}
              {collapsed ? null : (
                <SectionTitle>Management</SectionTitle>
              )}
              <NavigationGroup
                collapsed={collapsed}
                items={management}
                pathname={pathname}
                router={router}
              />
            </ScrollAreaContent>
          </ScrollArea>

          <div className="px-4 pt-2 pb-8">
            <Separator />

            <div className="pt-2">
              <div className="flex items-center gap-3 px-3">
                <Avatar>
                  <AvatarFallback>JD</AvatarFallback>
                </Avatar>
                <div className={cn("flex flex-col", !collapsed && "min-w-0")}>
                  <p className={cn("text-sm font-medium", !collapsed && "truncate")}>
                    Jane Doe
                  </p>
                  <p className="text-xs text-muted-foreground truncate">
                    admin@somotracker.test
                  </p>
                </div>
              </div>

              <div className="mt-2">
                <Button
                  onClick={() => router.push("/api/auth/logout")}
                  variant="destructive"
                  className="w-full text-xs py-1.5 gap-2"
                >
                  <LogOut className="h-3 w-3 mr-2" />
                  {collapsed ? null : "Sign out"}
                </Button>
              </div>
            </div>
          </div>
        </div>
      </aside>

      {/* Mobile sheet overlay */}
      <div
        className={cn(
          "fixed inset-0 z-40 bg-black/50 backdrop-blur-sm transition-opacity",
          mobileMenuOpen ? "opacity-100 pointer-events-auto" : "opacity-0 pointer-events-none"
        )}
        onClick={() => setMobileMenuOpen(false)}
      >
        <aside className="absolute top-0 right-0 h-full w-[16rem] bg-sidebar border-l border-sidebar-border flex flex-col shadow-lg animate-in slide-in-from-right-0 duration-300">
          <div className="flex items-center justify-between px-4 h-12 border-b border-sidebar-border">
            <div className="flex items-center gap-2">
              <div className="h-6 w-6 rounded-full bg-sidebar-primary flex items-center justify-center text-sidebar-primary-foreground font-bold">
                S
              </div>
              <span className="font-semibold text-sm tracking-tight">SomoTracker</span>
            </div>
            <button
              onClick={() => setMobileMenuOpen(false)}
              className="p-1 text-sidebar-foreground hover:bg-sidebar-accent rounded-md"
              aria-label="Close sidebar"
            >
              <X className="h-4 w-4" />
            </button>
          </div>

          <div className="flex-1 overflow-y-auto p-4">
            <div className="mb-4">
              <Input placeholder="Search…" className="h-8 text-xs" disabled />
            </div>

            <div className="mb-6">
              <p className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-3">
                Navigation
              </p>
              {navigation.map((item) => (
                <SidebarItemMobile
                  key={item.url}
                  item={item}
                  active={pathname === item.url}
                  onClick={() => {
                    router.push(item.url)
                    setMobileMenuOpen(false)
                  }}
                />
              ))}
            </div>

            <div className="mb-6">
              <p className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-3">
                Management
              </p>
              {management.map((item) => (
                <SidebarItemMobile
                  key={item.url}
                  item={item}
                  active={pathname === item.url}
                  onClick={() => {
                    router.push(item.url)
                    setMobileMenuOpen(false)
                  }}
                />
              ))}
            </div>
          </div>

          <div className="p-4 border-t border-sidebar-border">
            <Separator />
            <div className="pt-2 flex items-center gap-3">
              <Avatar>
                <AvatarFallback>JD</AvatarFallback>
              </Avatar>
              <div className="flex flex-col min-w-0">
                <p className="text-sm font-medium truncate">Jane Doe</p>
                <p className="text-xs text-muted-foreground truncate">
                  admin@somotracker.test
                </p>
              </div>
            </div>
            <div className="mt-3">
              <Button
                onClick={() => router.push("/api/auth/logout")}
                variant="destructive"
                className="w-full text-sm py-2 gap-2"
              >
                <LogOut className="h-3.5 w-3.5 mr-2" />
                Sign out
              </Button>
            </div>
          </div>
        </aside>
      </div>
    </div>
  )
}

function SectionTitle({ children }: { children: React.ReactNode }) {
  return (
    <h2 className="px-2 pt-3 pb-1 text-xs font-semibold uppercase tracking-wider text-sidebar-foreground/70">
      {children}
    </h2>
  )
}

function NavigationGroup({
  collapsed,
  items,
  pathname,
  router,
}: {
  collapsed: boolean
  items: SidebarItem[]
  pathname: string
  router: ReturnType<typeof useRouter>
}) {
  return (
    <div className="space-y-1">
      {items.map((item) => {
        const isActive = pathname === item.url
        return (
          <SidebarItem
            key={item.url}
            item={item}
            active={isActive}
            collapsed={collapsed}
            router={router}
          />
        )
      })}
    </div>
  )
}

function SidebarItem({
  item,
  active,
  collapsed,
  router,
}: {
  item: SidebarItem
  active: boolean
  collapsed: boolean
  router: ReturnType<typeof useRouter>
}) {
  return (
    <button
      onClick={() => router.push(item.url)}
      className={cn(
        "flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition-colors",
        active
          ? "bg-sidebar-primary text-sidebar-primary-foreground"
          : "text-sidebar-foreground hover:bg-sidebar-accent hover:text-sidebar-foreground",
        collapsed && "justify-center px-2"
      )}
      disabled={!collapsed}
      aria-current={active ? "page" : undefined}
    >
      <item.icon className={cn("h-4 w-4 shrink-0", active && "text-current")} />
      {!collapsed && (
        <span className="flex-1">{item.title}</span>
      )}
      {item.badge && !collapsed && (
        <Badge variant="secondary" className="h-5 w-5 shrink-0 text-xs">
          {item.badge}
        </Badge>
      )}
      {!collapsed && (
        <ChevronRight
          className="h-3 w-3 shrink-0 opacity-50 transition-opacity group-hover:opacity-100"
          aria-hidden
        />
      )}
    </button>
  )
}

function SidebarItemMobile({
  item,
  active,
  onClick,
}: {
  item: SidebarItem
  active: boolean
  onClick: () => void
}) {
  return (
    <button
      onClick={onClick}
      className={cn(
        "flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition-colors",
        active
          ? "bg-sidebar-primary text-sidebar-primary-foreground"
          : "text-sidebar-foreground hover:bg-sidebar-accent hover:text-sidebar-foreground"
      )}
      aria-current={active ? "page" : undefined}
    >
      <item.icon className={cn("h-4 w-4 shrink-0", active && "text-current")} />
      <span className="flex-1">{item.title}</span>
      {item.badge && (
        <Badge variant="secondary" className="h-5 w-5 shrink-0 text-xs">
          {item.badge}
        </Badge>
      )}
    </button>
  )
}
