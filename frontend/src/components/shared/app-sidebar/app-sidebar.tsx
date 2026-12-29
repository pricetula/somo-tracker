"use client";

import * as React from "react";

import { NavMain } from "./nav-main";
import { NavUser } from "./nav-user";
import { SchoolSwitcher } from "./school-switcher";
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarRail,
} from "@/components/ui/sidebar";
import {
  LayoutDashboard,
  User,
  UserCircle,
  UserPlus,
  GraduationCap,
  Calendar,
  Book,
  Settings,
  School,
  LayoutGrid,
  BookOpen,
  Users,
} from "lucide-react";

const navGroups = [
  {
    title: "Dashboard",
    icon: <LayoutDashboard />,
    links: [{ title: "Dashboard", href: "/", icon: <LayoutDashboard /> }],
  },
  {
    title: "Students",
    icon: <User />,
    links: [{ title: "Students", href: "/students", icon: <User /> }],
  },
  {
    title: "Users",
    icon: <Users />,
    links: [
      { title: "Teachers", href: "/teachers", icon: <User /> },
      { title: "Admins", href: "/admins", icon: <User /> },
      { title: "Owners", href: "/owners", icon: <User /> },
      { title: "Guardians", href: "/guardians", icon: <UserCircle /> },
      { title: "Invitations", href: "/invites", icon: <UserPlus /> },
    ],
  },
  {
    title: "Academics",
    icon: <GraduationCap />,
    links: [
      { title: "Classes", href: "/classes", icon: <LayoutGrid /> },
      { title: "Subjects", href: "/subjects", icon: <BookOpen /> },
      { title: "Academic Years", href: "/academic-years", icon: <Calendar /> },
      { title: "Terms", href: "/terms", icon: <Book /> },
    ],
  },
  {
    title: "Schools",
    icon: <School />,
    links: [{ title: "Schools", href: "/schools", icon: <School /> }],
  },
  {
    title: "Settings",
    icon: <Settings />,
    links: [{ title: "Settings", href: "/settings", icon: <Settings /> }],
  },
];

export function AppSidebar({ ...props }: React.ComponentProps<typeof Sidebar>) {
  return (
    <Sidebar collapsible="icon" {...props}>
      <SidebarHeader>
        <SchoolSwitcher />
      </SidebarHeader>
      <SidebarContent>
        <NavMain groups={navGroups} />
      </SidebarContent>
      <SidebarFooter>
        <NavUser />
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  );
}
