"use client";

import { useFormContext } from "react-hook-form";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";
import { ToastAction, ToastViewport } from "@/components/ui/toast";
import { useToast } from "@/components/ui/use-toast";
import type { GradingBand } from "../types/schools";

interface GradingBandsEditorProps {
  bands: GradingBand[];
  onSave: (bands: GradingBand[]) => Promise<void>;
  isPending: boolean;
}

export function GradingBandsEditor({ bands, onSave, isPending }: GradingBandsEditorProps) {
  const { toast } = useToast();

  return (
    <div className="space-y-4">
      <Separator>Grading Bands</Separator>
      <div className="rounded-md border p-4 space-y-4">
        <table className="w-full border-collapse caption-bottom">
          <thead>
            <tr className="border-b border-border">
              <th className="h-12 text-left align-middle font-medium text-muted-foreground w-[100px]">Grade</th>
              <th className="h-12 text-left align-middle font-medium text-muted-foreground">Min Score</th>
              <th className="h-12 text-left align-middle font-medium text-muted-foreground">Max Score</th>
              <th className="h-12 text-right align-middle font-medium text-muted-foreground">Sort Order</th>
            </tr>
          </thead>
          <tbody>
            {bands.map((band, index) => (
              <tr key={band.id} className="border-b border-border transition-colors hover:bg-muted/50">
                <td className="p-4 align-middle">
                  <Input
                    value={band.grade ?? ""}
                    onChange={(e) => {
                      const updated = [...bands];
                      updated[index].grade = e.target.value;
                    }}
                  />
                </td>
                <td className="p-4 align-middle">
                  <Input
                    type="number"
                    step="0.01"
                    value={band.minScore ?? ""}
                    onChange={(e) => {
                      const updated = [...bands];
                      updated[index].minScore = e.target.value;
                    }}
                  />
                </td>
                <td className="p-4 align-middle">
                  <Input
                    type="number"
                    step="0.01"
                    value={band.maxScore ?? ""}
                    onChange={(e) => {
                      const updated = [...bands];
                      updated[index].maxScore = e.target.value;
                    }}
                  />
                </td>
                <td className="p-4 align-middle text-right">
                  <Input
                    type="number"
                    value={band.sortOrder ?? 0}
                    onChange={(e) => {
                      const updated = [...bands];
                      updated[index].sortOrder = parseInt(e.target.value) || 0;
                    }}
                  />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        <Button
          onClick={async () => {
            try {
              await onSave(bands);
              toast({ title: "Grading bands saved" });
            } catch (err) {
              toast({ title: "Failed to save grading bands", variant: "destructive" });
            }
          }}
          disabled={isPending}
          className="w-full"
        >
          {isPending ? "Saving…" : "Save Grading Bands"}
        </Button>
      </div>
    </div>
  );
}
