"use client";

import Link from "next/link";
import { cn } from "@/lib/utils";
import { Button } from "@/components/ui/button";
import { buttonVariants } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

export default function AddUserPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="font-semibold">Add User</h1>
        <p className="text-muted-foreground">
          Invite a new user to your organization.
        </p>
      </div>

      <form className="space-y-4 max-w-md">
        <div className="space-y-2">
          <Label htmlFor="email">Email address</Label>
          <Input id="email" type="email" placeholder="name@school.edu" />
        </div>
        <div className="space-y-2">
          <Label htmlFor="full_name">Full name</Label>
          <Input id="full_name" placeholder="Jane Doe" />
        </div>
        <div className="space-y-2">
          <Label htmlFor="role">Role</Label>
          <select id="role" defaultValue="teacher" className="border border-input bg-background px-3 py-2 text-sm rounded-md focus:outline-none focus:ring-2 focus:ring-ring/50">
            <option value="viewer">Viewer</option>
            <option value="teacher">Teacher</option>
            <option value="admin">Admin</option>
            <option value="owner">Owner</option>
          </select>
        </div>
        <div className="flex items-center gap-2">
          <Button type="submit">Add user</Button>
          <Link
            href="/users"
            className={cn(
              buttonVariants({ variant: "outline", size: "sm" }),
              "flex items-center gap-2"
            )}
          >
            Cancel
          </Link>
        </div>
      </form>
    </div>
  );
}
