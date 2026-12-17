"use client";

import * as React from "react";
import { useTheme } from "next-themes";

import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { MoonIcon, MonitorIcon, SunIcon } from "lucide-react";

type ModeToggleProps = {
  className?: string;
};

const MODE_ICONS: Record<string, React.ReactNode> = {
  light: <SunIcon className="size-4" />,
  dark: <MoonIcon className="size-4" />,
  system: <MonitorIcon className="size-4" />,
};

const MODE_LABELS: Record<string, string> = {
  light: "Light",
  dark: "Dark",
  system: "System",
};

export function ModeToggle({ className }: ModeToggleProps = {}) {
  const { theme, setTheme, resolvedTheme } = useTheme();

  const activeTheme = resolvedTheme ?? theme ?? "system";

  const handleSetTheme = (next: string) => {
    setTheme(next);
  };

  return (
    <DropdownMenu>
      <DropdownMenuTrigger>
        <Button
          variant="outline"
          size="icon-sm"
          aria-label="Theme mode"
          className={cn("data-[state=open]:bg-accent", className)}
        >
          {MODE_ICONS[activeTheme]}
          <span className="sr-only">{MODE_LABELS[theme ?? "system"]}</span>
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" className="w-48">
        <DropdownMenuLabel className="font-medium uppercase tracking-wider text-xs">
          Appearance
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        <DropdownMenuItem
          onClick={() => setTheme("light")}
          className={cn(
            theme === "light" ? "bg-accent text-accent-foreground" : "",
            theme === "light" ? "pr-9" : ""
          )}
        >
          <SunIcon className="mr-2 size-4" />
          Light
          {theme === "light" && (
            <span className="ml-auto text-xs font-medium">✓</span>
          )}
        </DropdownMenuItem>
        <DropdownMenuItem
          onClick={() => setTheme("dark")}
          className={cn(
            theme === "dark" ? "bg-accent text-accent-foreground" : "",
            theme === "dark" ? "pr-9" : ""
          )}
        >
          <MoonIcon className="mr-2 size-4" />
          Dark
          {theme === "dark" && (
            <span className="ml-auto text-xs font-medium">✓</span>
          )}
        </DropdownMenuItem>
        <DropdownMenuItem
          onClick={() => setTheme("system")}
          className={cn(
            theme === "system" ? "bg-accent text-accent-foreground" : "",
            theme === "system" ? "pr-9" : ""
          )}
        >
          <MonitorIcon className="mr-2 size-4" />
          System
          {theme === "system" && (
            <span className="ml-auto text-xs font-medium">✓</span>
          )}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
