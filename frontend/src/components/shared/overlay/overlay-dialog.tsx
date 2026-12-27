"use client";

import { useRouter } from "next/navigation";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";

interface OverlayDialogProps {
  title: string;
  description?: string;
  children: React.ReactNode;
}

/**
 * Reusable dialog wrapper for route-driven overlays.
 *
 * Renders its children inside a centered dialog over the still-mounted
 * parent page. Closes (router.back()) on Close button, Escape, overlay
 * click, or browser Back.
 */
export function OverlayDialog({
  title,
  description,
  children,
}: Readonly<OverlayDialogProps>) {
  const router = useRouter();

  return (
    <Dialog
      open
      onOpenChange={(next) => {
        if (!next) {
          router.back();
        }
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          {description && <DialogDescription>{description}</DialogDescription>}
        </DialogHeader>
        {children}
        <DialogFooter>
          <Button variant="outline" onClick={() => router.back()}>
            Close
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
