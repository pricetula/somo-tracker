"use client"

import * as React from "react"
import { cn } from "@/lib/utils"

const Switch = React.forwardRef<
  HTMLInputElement,
  React.InputHTMLAttributes<HTMLInputElement>
>(({ className, checked, defaultChecked, onChange, ...props }, ref) => (
  <input
    type="checkbox"
    role="switch"
    ref={ref}
    checked={checked}
    defaultChecked={defaultChecked}
    onChange={onChange}
    className={cn(
      "peer sr-only focus:visible:outline-none",
      className
    )}
    {...props}
  />
))
Switch.displayName = "Switch"

export { Switch }
