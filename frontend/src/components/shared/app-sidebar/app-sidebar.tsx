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
  Users,
  BookOpenCheck,
  ListChecks,
  ArrowUpAZ,
  BriefcaseBusiness,
  DollarSign,
  HandCoins,
  LibraryBig,
  Bed,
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
      { title: "Viewers", href: "/viewers", icon: <User /> },
      { title: "Parents", href: "/parents", icon: <UserCircle /> },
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
    title: "Assessment",
    icon: <BookOpenCheck />,
    links: [
      { title: "Exams", href: "/exams", icon: <ListChecks /> },
      { title: "Grades", href: "/grades", icon: <ArrowUpAZ /> },
    ],
  },
  {
    title: "Operations",
    icon: <BriefcaseBusiness />,
    links: [
      { title: "Attendance", href: "/attendance", icon: <CalendarCheck /> },
      { title: "Timetable", href: "/timetable", icon: <Clock /> },
      { title: "Events", href: "/events", icon: <Calendar /> },
    ],
  },
  {
    title: "Finance",
    icon: <DollarSign />,
    links: [{ title: "Fees", href: "/fees", icon: <DollarSign /> }],
  },
  {
    title: "Library",
    icon: <LibraryBig />,
    links: [
      { title: "Books", href: "/library/books", icon: <Book /> },
      { title: "Members", href: "/library/members", icon: <User /> },
      { title: "Loans", href: "/library/loans", icon: <HandCoins /> },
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
    icon: <Bed />,
    links: [
      { title: "Rooms", href: "/hostel/rooms", icon: <Building2 /> },
      { title: "Allocations", href: "/hostel/allocations", icon: <UserPlus /> },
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
