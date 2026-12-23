"use client";

import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetFooter,
  SheetTitle,
  SheetDescription,
} from "@/components/ui/sheet";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { TeacherDetailContent } from "./teacher-detail-content";
import type { Teacher } from "../api/teachers.api";

interface TeacherDetailSheetProps {
  teacher: Teacher;
  open?: boolean;
  onClose?: () => void;
}

export function TeacherDetailSheet({
  teacher,
  open = true,
  onClose,
}: TeacherDetailSheetProps) {
  return (
    <Sheet open={open} onOpenChange={(next) => {
      if (!next) onClose?.();
    }}>
      <SheetContent side="right" className="sm:max-w-[400px]">
        <SheetHeader>
          <SheetTitle>{teacher.full_name}</SheetTitle>
          <SheetDescription>{teacher.employee_number}</SheetDescription>
        </SheetHeader>
        <Separator className="my-4" />
        <TeacherDetailContent teacher={teacher} />
        <SheetFooter>
          <Button variant="outline" onClick={() => onClose?.()}>
            Close
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
