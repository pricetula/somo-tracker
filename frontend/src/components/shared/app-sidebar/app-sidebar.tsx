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
  GraduationCap,
  BarChart3,
  Calendar,
  CreditCard,
  Book,
  Bus,
  Building2,
  Settings,
  School,
  Plus,
  LayoutGrid,
  BookOpen,
  BarChart2,
  CalendarCheck,
  Clock,
  Send,
  Map,
  Truck,
  UserPlus,
} from "lucide-react";

const navGroups = [
  {
    title: "Dashboard",
    icon: <LayoutDashboard />,
    links: [
      { title: "Dashboard", href: "/", icon: <LayoutDashboard /> },
    ],
  },
  {
    title: "Students",
    icon: <User />,
    links: [{ title: "Students", href: "/students", icon: <User /> }],
  },
  {
    title: "Staff & Guardians",
    icon: <UserCircle />,
    links: [
      { title: "Teachers", href: "/teachers", icon: <User /> },
      { title: "Parents", href: "/parents", icon: <UserCircle /> },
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
    title: "Assessment",
    icon: <BarChart3 />,
    links: [
      { title: "Exams", href: "/exams", icon: <BarChart3 /> },
      { title: "Grades", href: "/grades", icon: <BarChart2 /> },
    ],
  },
  {
    title: "Operations",
    icon: <Calendar />,
    links: [
      { title: "Attendance", href: "/attendance", icon: <CalendarCheck /> },
      { title: "Timetable", href: "/timetable", icon: <Clock /> },
      { title: "Events", href: "/events", icon: <Calendar /> },
    ],
  },
  {
    title: "Finance",
    icon: <CreditCard />,
    links: [{ title: "Fees", href: "/fees", icon: <CreditCard /> }],
  },
  {
    title: "Library",
    icon: <Book />,
    links: [
      { title: "Books", href: "/library/books", icon: <Book /> },
      { title: "Members", href: "/library/members", icon: <User /> },
      { title: "Loans", href: "/library/loans", icon: <Send /> },
    ],
  },
  {
    title: "Transport",
    icon: <Bus />,
    links: [
      { title: "Routes", href: "/transport/routes", icon: <Map /> },
      { title: "Vehicles", href: "/transport/vehicles", icon: <Truck /> },
    ],
  },
  {
    title: "Hostel / Dormitory",
    icon: <Building2 />,
    links: [
      { title: "Rooms", href: "/hostel/rooms", icon: <Building2 /> },
      { title: "Allocations", href: "/hostel/allocations", icon: <UserPlus /> },
    ],
  },
  {
    title: "Settings",
    icon: <Settings />,
    links: [{ title: "Settings", href: "/settings", icon: <Settings /> }],
  },
];

const adminLinks = [
  { title: "Schools", href: "/schools", icon: <School /> },
  { title: "Add School", href: "/schools/add", icon: <Plus /> },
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
        <div className="flex flex-col gap-2 p-2 border-t border-sidebar-border">
          {adminLinks.map((link) => (
            <a
              key={link.title}
              href={link.href}
              className="flex h-8 items-center gap-2 rounded-md px-2 text-sidebar-foreground text-xs hover:bg-sidebar-accent hover:text-sidebar-accent-foreground"
            >
              {link.icon}
              <span>{link.title}</span>
            </a>
          ))}
        </div>
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  );
}
