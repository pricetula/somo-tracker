"use client";

import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";
import { Switch } from "@/components/ui/switch";
import { useToast } from "@/components/ui/use-toast";
import type { AcademicYear } from "../types/schools";

interface AcademicYearsEditorProps {
  years: AcademicYear[];
  schoolId: string;
  onSave: (years: AcademicYear[]) => Promise<void>;
  isPending: boolean;
}

export function AcademicYearsEditor({
  years,
  schoolId,
  onSave,
  isPending,
}: AcademicYearsEditorProps) {
  const [localYears, setLocalYears] = useState<AcademicYear[]>(years);
  const { toast } = useToast();

  const addYear = () => {
    setLocalYears([
      ...localYears,
      {
        id: "",
        schoolId,
        yearLabel: "",
        startDate: "",
        endDate: "",
        isActive: false,
      },
    ]);
  };

  const removeYear = (index: number) => {
    setLocalYears(localYears.filter((_, i) => i !== index));
  };

  const updateField = (
    index: number,
    field: keyof AcademicYear,
    value: string | boolean,
  ) => {
    const updated = [...localYears];
    updated[index] = { ...updated[index], [field]: value };
    setLocalYears(updated);
  };

  return (
    <div className="space-y-4">
      <Separator>Academic Years</Separator>
      <div className="rounded-md border p-4 space-y-4">
        <div className="flex justify-between items-center">
          <h3 className="text-sm font-medium">Academic Years</h3>
          <Button size="sm" onClick={addYear} disabled={isPending}>
            + Add Year
          </Button>
        </div>

        <table className="w-full border-collapse caption-bottom">
          <thead>
            <tr className="border-b border-border">
              <th className="h-12 text-left align-middle font-medium text-muted-foreground w-[160px]">
                Year Label
              </th>
              <th className="h-12 text-left align-middle font-medium text-muted-foreground">
                Start Date
              </th>
              <th className="h-12 text-left align-middle font-medium text-muted-foreground">
                End Date
              </th>
              <th className="h-12 text-left align-middle font-medium text-muted-foreground w-[100px]">
                Active
              </th>
              <th className="h-12 text-right align-middle font-medium text-muted-foreground w-[80px]">
                Actions
              </th>
            </tr>
          </thead>
          <tbody>
            {localYears.map((year, index) => (
              <tr
                key={year.id || index}
                className="border-b border-border transition-colors hover:bg-muted/50"
              >
                <td className="p-4 align-middle">
                  <Input
                    value={year.yearLabel}
                    placeholder="e.g. 2024-2025"
                    onChange={(e) =>
                      updateField(index, "yearLabel", e.target.value)
                    }
                    disabled={isPending}
                  />
                </td>
                <td className="p-4 align-middle">
                  <Input
                    type="date"
                    value={year.startDate}
                    onChange={(e) =>
                      updateField(index, "startDate", e.target.value)
                    }
                    disabled={isPending}
                  />
                </td>
                <td className="p-4 align-middle">
                  <Input
                    type="date"
                    value={year.endDate}
                    onChange={(e) =>
                      updateField(index, "endDate", e.target.value)
                    }
                    disabled={isPending}
                  />
                </td>
                <td className="p-4 align-middle">
                  <Switch
                    checked={year.isActive}
                    onChange={(e) =>
                      updateField(index, "isActive", e.target.checked)
                    }
                    disabled={isPending}
                  />
                </td>
                <td className="p-4 align-middle text-right">
                  <Button
                    size="sm"
                    variant="destructive"
                    onClick={() => removeYear(index)}
                    disabled={isPending}
                  >
                    {year.id ? "Delete" : "Remove"}
                  </Button>
                </td>
              </tr>
            ))}
            {localYears.length === 0 && (
              <tr>
                <td className="p-4 align-middle text-center text-muted-foreground py-4" colSpan={5}>
                  No academic years found. Add a year to get started.
                </td>
              </tr>
            )}
          </tbody>
        </table>

        <Button
          onClick={async () => {
            try {
              await onSave(localYears);
              toast({ title: "Academic years saved" });
            } catch (err) {
              toast({
                title: "Failed to save academic years",
                variant: "destructive",
              });
            }
          }}
          disabled={isPending}
          className="w-full"
        >
          {isPending ? "Saving…" : "Save Academic Years"}
        </Button>
      </div>
    </div>
  );
}
