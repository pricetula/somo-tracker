"use client"

import * as React from "react"
import { cn } from "@/lib/utils"

const Separator = React.forwardRef<
  HTMLDivElement,
  React.HTMLAttributes<HTMLDivElement>
>(({ className, ...props }, ref) => (
  <div
    ref={ref}
    role="separator"
    className={cn(
      "flex w-full items-center border-t border-border",
      className
    )}
    {...props}
  />
))
Separator.displayName = "Separator"

export { Separator }
