"use client";

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";
import { Switch } from "@/components/ui/switch";
import { useToast } from "@/components/ui/use-toast";
import type { SchoolSubject } from "../types/schools";

interface SubjectsEditorProps {
  subjects: SchoolSubject[];
  onSave: (subjects: SchoolSubject[]) => Promise<void>;
  isPending: boolean;
}

export function SubjectsEditor({ subjects, onSave, isPending }: SubjectsEditorProps) {
  const { toast } = useToast();

  return (
    <div className="space-y-4">
      <Separator>Subjects</Separator>
      <div className="rounded-md border p-4 space-y-4">
        <table className="w-full border-collapse caption-bottom">
          <thead>
            <tr className="border-b border-border">
              <th className="h-12 text-left align-middle font-medium text-muted-foreground">Code</th>
              <th className="h-12 text-left align-middle font-medium text-muted-foreground">Name</th>
              <th className="h-12 text-left align-middle font-medium text-muted-foreground w-[120px]">Compulsory</th>
              <th className="h-12 text-left align-middle font-medium text-muted-foreground w-[100px]">Active</th>
            </tr>
          </thead>
          <tbody>
            {subjects.map((subject, index) => (
              <tr key={subject.id} className="border-b border-border transition-colors hover:bg-muted/50">
                <td className="p-4 align-middle">{subject.code}</td>
                <td className="p-4 align-middle">{subject.name}</td>
                <td className="p-4 align-middle">
                  <Switch
                    checked={subject.isCompulsory}
                    onChange={(e) => {
                      const checked = e.target.checked;
                      const updated = [...subjects];
                      updated[index].isCompulsory = checked;
                    }}
                  />
                </td>
                <td className="p-4 align-middle">
                  <Switch
                    checked={subject.isActive}
                    onChange={(e) => {
                      const checked = e.target.checked;
                      const updated = [...subjects];
                      updated[index].isActive = checked;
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
              await onSave(subjects);
              toast({ title: "Subjects saved" });
            } catch (err) {
              toast({ title: "Failed to save subjects", variant: "destructive" });
            }
          }}
          disabled={isPending}
          className="w-full"
        >
          {isPending ? "Saving…" : "Save Subjects"}
        </Button>
      </div>
    </div>
  );
}
