"use client";

import { useRouter } from "next/navigation";
import { ModeToggle } from "@/components/shared/mode-toggle";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import {
  useActiveAcademicYear,
  useLockAcademicYear,
  useUnlockAcademicYear,
} from "@/features/academic-years/hooks/use-academic-years";
import { Lock, Unlock, Plus, AlertTriangle } from "lucide-react";

export default function SettingsPage() {
  const router = useRouter();
  const { data: activeYear, isLoading, error } = useActiveAcademicYear();
  const { mutate: lockYear, isPending: locking } = useLockAcademicYear();
  const { mutate: unlockYear, isPending: unlocking } = useUnlockAcademicYear();

  return (
    <div className="space-y-6">
      <ModeToggle />

      <div className="rounded-lg border border-muted-background p-6">
        <div className="flex items-center justify-between mb-4">
          <div>
            <h2 className="text-lg font-semibold">Academic Year</h2>
            <p className="text-sm text-muted-foreground">
              Manage the school's active academic year.
            </p>
          </div>
        </div>

        {isLoading ? (
          <div className="h-40 flex items-center justify-center text-muted-foreground">
            Loading…
          </div>
        ) : error ? (
          <div className="rounded-lg border border-destructive/50 bg-destructive/10 p-4">
            <div className="flex">
              <AlertTriangle className="mr-2 h-4 w-4 text-destructive" />
              <div>
                <h3 className="text-sm font-semibold text-destructive">
                  Error loading academic year
                </h3>
                <p className="text-xs text-muted-foreground">
                  {error.message}
                </p>
              </div>
            </div>
          </div>
        ) : activeYear ? (
          <>
            <div className="flex items-center justify-between mb-4">
              <div>
                <span className="text-sm font-medium">{activeYear.year_label}</span>
                <p className="text-xs text-muted-foreground">
                  {new Date(activeYear.start_date).toLocaleDateString()} —{" "}
                  {new Date(activeYear.end_date).toLocaleDateString()}
                </p>
              </div>
              <div className="flex gap-2">
                <Badge
                  variant={activeYear.is_active ? "default" : "secondary"}
                >
                  {activeYear.is_active ? "Active" : "Inactive"}
                </Badge>
                <Badge
                  variant={
                    activeYear.is_locked ? "destructive" : "outline"
                  }
                >
                  {activeYear.is_locked ? "Locked" : "Unlocked"}
                </Badge>
              </div>
            </div>
            <div className="flex gap-2">
              {activeYear.is_locked ? (
                <Button
                  variant="outline"
                  disabled={unlocking}
                  onClick={() => unlockYear(activeYear.id)}
                >
                  <Unlock className="mr-2 h-4 w-4" />
                  Unlock year
                </Button>
              ) : (
                <Button
                  disabled={locking}
                  onClick={() => lockYear(activeYear.id)}
                >
                  <Lock className="mr-2 h-4 w-4" />
                  Lock year
                </Button>
              )}
              <Button
                variant="outline"
                size="sm"
                onClick={() => router.push("/academic-years")}
              >
                Manage all years
              </Button>
            </div>
          </>
        ) : (
          <>
            <div className="rounded-lg border border-destructive/50 bg-destructive/10 p-4">
              <div className="flex">
                <AlertTriangle className="mr-2 h-4 w-4 text-destructive" />
                <div>
                  <h3 className="text-sm font-semibold text-destructive">
                    No active academic year
                  </h3>
                  <p className="text-xs text-muted-foreground">
                    Please create an academic year before recording attendance or
                    assessments.
                  </p>
                </div>
              </div>
            </div>
            <Button
              onClick={() => router.push("/academic-years")}
            >
              <Plus className="mr-2 h-4 w-4" /> Create academic year
            </Button>
          </>
        )}
      </div>
    </div>
  );
}
