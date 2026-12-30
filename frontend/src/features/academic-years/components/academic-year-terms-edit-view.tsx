"use client";

import { useRouter } from "next/navigation";
import { useState, useCallback, useMemo } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { format, parseISO, differenceInCalendarDays } from "date-fns";
import type { DateRange } from "react-day-picker";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Card, CardContent } from "@/components/ui/card";
import { Calendar } from "@/components/ui/calendar";
import {
  Form,
  FormControl,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
import {
  useUpdateAcademicYear,
  useAcademicYear,
} from "@/features/academic-years/hooks/use-academic-years";
import {
  useUpdateAcademicTerm,
  useAcademicTerms,
} from "@/features/academic-terms/hooks/use-academic-terms";
import { academicYearTermsSchema } from "@/features/academic-years/schemas/academic-year-terms.schema";
import { useToast } from "@/components/ui/use-toast";

interface TermDraft {
  term_name: string;
  start_date: string;
  end_date: string;
  id?: string;
}

interface AcademicYearTermsEditViewProps {
  yearId: string;
  onExit?: () => void;
}

const TERM_COLORS = [
  "#3b82f6", // blue
  "#8b5cf6", // violet
  "#ef4444", // red
  "#10b981", // emerald
  "#f59e0b", // amber
  "#ec4899", // pink
];

export default function AcademicYearTermsEditView({
  yearId,
  onExit,
}: Readonly<AcademicYearTermsEditViewProps>) {
  return (
    <Calendar
      mode="range"
      defaultMonth={new Date()}
      captionLayout="dropdown"
      formatters={{
        formatMonthDropdown: (date) =>
          date.toLocaleString("default", { month: "long" }),
      }}
      className="[--cell-size:--spacing(10)] md:[--cell-size:--spacing(12)]"
    />
  );
}
