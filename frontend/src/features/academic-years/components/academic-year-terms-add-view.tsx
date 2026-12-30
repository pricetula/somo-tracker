"use client";

import { Calendar } from "@/components/ui/calendar";

export default function AcademicYearTermsAddView() {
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
