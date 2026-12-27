"use client";

import { useRouter } from "next/navigation";

import {
  Sheet,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from "@/components/ui/sheet";
import { Button } from "@/components/ui/button";

interface OverlaySheetProps {
  title: string;
  description?: string;
  children: React.ReactNode;
}

/**
 * Reusable sheet wrapper for route-driven overlays.
 *
 * Renders its children inside a right-hand sheet over the still-mounted
 * parent page. Closes (router.back()) on Close button, Escape, overlay
 * click, or browser Back — all funnel through onOpenChange.
 */
export function OverlaySheet({
  title,
  description,
  children,
}: Readonly<OverlaySheetProps>) {
  const router = useRouter();

  return (
    <Sheet
      open
      onOpenChange={(next) => {
        if (!next) {
          router.back();
        }
      }}
    >
      <SheetContent side="right" className="sm:max-w-[400px]">
        <SheetHeader>
          <SheetTitle>{title}</SheetTitle>
          {description && <SheetDescription>{description}</SheetDescription>}
        </SheetHeader>
        {children}
        <SheetFooter>
          <Button variant="outline" onClick={() => router.back()}>
            Close
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
