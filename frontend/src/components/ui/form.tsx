"use client"

import * as React from "react"
import * as FormPrimitives from "react-hook-form"

import { cn } from "@/lib/utils"

const Form = FormPrimitives.Form

const FormItem = React.forwardRef<
  React.ElementRef<"div">,
  React.PropsWithoutRef<React.ComponentPropsWithoutRef<"div">>
>(({ className, ...props }, ref) => (
  <div ref={ref} className={cn("space-y-2", className)} {...props} />
))
FormItem.displayName = "FormItem"

const FormLabel = React.forwardRef<
  React.ElementRef<"label">,
  React.PropsWithoutRef<React.ComponentPropsWithoutRef<"label">>
>(({ className, ...props }, ref) => (
  <label
    ref={ref}
    className={cn(
      "text-sm font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70",
      className
    )}
    {...props}
  />
))
FormLabel.displayName = "FormLabel"

const FormControl = React.forwardRef<
  React.ElementRef<"div">,
  React.PropsWithoutRef<React.ComponentPropsWithoutRef<"div">>
>(({ className, ...props }, ref) => (
  <div ref={ref} className={cn(className)} {...props} />
))
FormControl.displayName = "FormControl"

const FormMessage = React.forwardRef<
  React.ElementRef<"p">,
  React.PropsWithoutRef<React.ComponentPropsWithoutRef<"p">> & {
    children?: React.ReactNode
    className?: string
  }
>(({ className, children, ...props }, ref) => (
  <p
    ref={ref}
    className={cn("text-sm font-medium text-destructive", className)}
    {...props}
  >
    {children}
  </p>
))
FormMessage.displayName = "FormMessage"

export {
  Form,
  FormItem,
  FormLabel,
  FormControl,
  FormMessage,
}
