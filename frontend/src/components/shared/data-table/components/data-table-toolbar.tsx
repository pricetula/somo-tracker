"use client";

import Link from "next/link";
import { cn } from "@/lib/utils";
import { Button, buttonVariants } from "@/components/ui/button";
import { Plus } from "lucide-react";

interface DataTableToolbarProps {
  /**
   * Optional URL for an "Add" action. When provided, a link button (+) is
   * rendered that navigates to this URL on click.
   */
  addUrl?: string;
}

export function DataTableToolbar({ addUrl }: DataTableToolbarProps) {
  return (
    <div className="flex items-center justify-between gap-3 border-b border-background pb-2">
      <div className="shrink-0" />
      <div className="flex items-center gap-2 flex-wrap shrink-0">
        {addUrl && (
          <Link
            href={addUrl}
            className={cn(
              buttonVariants({ variant: "default", size: "xs" }),
              "flex items-center gap-1.5 shrink-0",
            )}
          >
            <Plus className="size-3.5" />
            Add
          </Link>
        )}
      </div>
    </div>
  );
}
