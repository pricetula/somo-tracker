"use client"

import { toast } from "@/components/ui/toast"

export function useToast() {
  return {
    toast: ({ title, description, variant }: { title: string; description?: string; variant?: "default" | "destructive" }) => {
      (toast as any).show({
        title,
        description,
        ...(variant === "destructive" && { type: "error" }),
      })
    },
  }
}
