"use client";

import { useEffect, useState } from "react";
import { useSchools } from "@/features/schools";
import { Button } from "@/components/ui/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Separator } from "@/components/ui/separator";
import { useToast } from "@/components/ui/use-toast";
import { useRouter } from "next/navigation";

export default function SchoolsListPage() {
  const { data: schools, isPending, error } = useSchools();
  const router = useRouter();
  const { toast } = useToast();
  const [selectedSchoolId, setSelectedSchoolId] = useState<string | null>(null);

  useEffect(() => {
    if (error) {
      toast({
        title: "Failed to load schools",
        description: error.message,
        variant: "destructive",
      });
    }
  }, [error, toast]);

  if (isPending) {
    return (
      <div className="flex items-center justify-center min-h-screen p-4">
        <div className="animate-pulse rounded-full h-8 w-8 bg-muted" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Schools</h1>
          <p className="text-muted-foreground">
            Manage school configuration for your organization.
          </p>
        </div>
        <Button onClick={() => router.push("/onboarding")} variant="outline">
          Create School
        </Button>
      </div>

      <div className="rounded-md border">
        <Separator>Your Schools</Separator>
        <div className="overflow-x-auto">
          <table className="w-full border-collapse caption-bottom">
            <thead>
              <tr className="border-b border-border">
                <th className="h-12 text-left align-middle font-medium text-muted-foreground">Name</th>
                <th className="h-12 text-left align-middle font-medium text-muted-foreground">Status</th>
                <th className="h-12 text-right align-middle font-medium text-muted-foreground">Actions</th>
              </tr>
            </thead>
            <tbody>
              {(schools ?? []).map((school) => (
                <tr
                  key={school.id}
                  onClick={() => setSelectedSchoolId(school.id ?? "")}
                  className="cursor-pointer hover:bg-muted/50 transition-colors"
                >
                  <td className="p-4 align-middle font-medium">{school.name}</td>
                  <td className="p-4 align-middle">
                    <span
                      className={`inline-flex items-center rounded-full px-2 py-1 text-xs font-medium ${
                        school.status === "ACTIVE"
                          ? "bg-green-100 text-green-800"
                          : "bg-amber-100 text-amber-800"
                      }`}
                    >
                      {school.status}
                    </span>
                  </td>
                  <td className="p-4 align-middle text-right">
                    <Button
                      size="sm"
                      onClick={(e) => {
                        e.stopPropagation();
                        router.push(`/schools/${school.id}`);
                      }}
                    >
                      Configure
                    </Button>
                  </td>
                </tr>
              ))}
              {(schools ?? []).length === 0 && (
                <tr>
                  <td className="p-4 align-middle text-center text-muted-foreground py-4" colSpan={3}>
                    No schools found. Create a school to get started.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>

      {selectedSchoolId && (
        <div className="rounded-md border p-6">
          <h2 className="text-lg font-semibold">Configure School</h2>
          <p className="text-muted-foreground text-sm mb-4">
            Configure grading scales, subjects, and academic terms.
          </p>
          <Button
            onClick={() => router.push(`/schools/${selectedSchoolId}`)}
            className="w-full"
          >
            Open School Configuration
          </Button>
        </div>
      )}
    </div>
  );
}
