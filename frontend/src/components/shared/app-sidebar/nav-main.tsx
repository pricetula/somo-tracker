"use client"

import { usePathname } from "next/navigation"
import Link from "next/link"
import { ChevronRightIcon } from "lucide-react"

import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible"
import {
  SidebarGroup,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
} from "@/components/ui/sidebar"

type NavLink = {
  title: string
  href: string
  icon: React.ReactNode
}

type NavGroup = {
  title: string
  icon: React.ReactNode
  links: NavLink[]
}

export function NavMain({ groups }: { groups: NavGroup[] }) {
  const pathname = usePathname()

  const isActive = (href: string) => {
    if (href === "/") return pathname === "/"
    return pathname === href || pathname.startsWith(`${href}/`)
  }

  const isGroupActive = (links: NavLink[]) =>
    links.some((link) => isActive(link.href))

  return (
    <>
      {groups.map((group) => {
        const isSingleLink = group.links.length === 1
        const singleLink = group.links[0]
        const active = isSingleLink
          ? isActive(singleLink.href)
          : isGroupActive(group.links)

        if (isSingleLink) {
          return (
            <SidebarGroup key={group.title}>
              <SidebarMenu>
                <SidebarMenuItem key={singleLink.title}>
                  <SidebarMenuButton
                    render={<Link href={singleLink.href} />}
                    isActive={active}
                  >
                    {singleLink.icon}
                    <span>{singleLink.title}</span>
                  </SidebarMenuButton>
                </SidebarMenuItem>
              </SidebarMenu>
            </SidebarGroup>
          )
        }

        return (
          <SidebarGroup key={group.title}>
            <SidebarMenu>
              <Collapsible
                defaultOpen={active}
                className="group/collapsible"
                render={<SidebarMenuItem />}
              >
                <CollapsibleTrigger render={<SidebarMenuButton />}>
                  {group.icon}
                  <span>{group.title}</span>
                  <ChevronRightIcon
                    className="ml-auto transition-transform duration-200 group-data-open/collapsible:rotate-90"
                  />
                </CollapsibleTrigger>
                <CollapsibleContent>
                  <SidebarMenuSub>
                    {group.links.map((link) => {
                      const linkActive = isActive(link.href)
                      return (
                        <SidebarMenuSubItem key={link.title}>
                          <SidebarMenuSubButton
                            render={<Link href={link.href} />}
                            isActive={linkActive}
                            size="md"
                          >
                            {link.icon}
                            <span>{link.title}</span>
                          </SidebarMenuSubButton>
                        </SidebarMenuSubItem>
                      )
                    })}
                  </SidebarMenuSub>
                </CollapsibleContent>
              </Collapsible>
            </SidebarMenu>
          </SidebarGroup>
        )
      })}
    </>
  )
}
