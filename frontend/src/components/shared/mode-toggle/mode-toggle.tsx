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
  const { theme, setTheme } = useTheme();
  const [mounted, setMounted] = React.useState(false);

  // Mount detection: render null on SSR/hydration to avoid theme mismatch,
  // then populate after client mount. The setState-in-effect is intentional
  // here — it's the standard React pattern for mount-based conditional rendering.
  React.useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setMounted(true);
  }, []);

  // Before mount, theme is unknown (SSR). Render nothing to avoid
  // hydration mismatch when next-themes resolves the stored preference
  // (e.g. "dark" from localStorage) on the client.
  if (!mounted) {
    return null;
  }

  const activeTheme = theme ?? "system";

  const handleSetTheme = (next: string) => {
    setTheme(next);
  };

  return (
    <>
      <SunIcon className="mr-2 size-4" onClick={() => setTheme("light")} />
      <MoonIcon className="mr-2 size-4" onClick={() => setTheme("dark")} />
      <MonitorIcon className="mr-2 size-4" onClick={() => setTheme("system")} />
    </>
  );
}
