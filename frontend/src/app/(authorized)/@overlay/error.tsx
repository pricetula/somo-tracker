"use client";

import { Button } from "@/components/ui/button";

export default function OverlayError({
  reset,
}: Readonly<{
  error: Error & { digest?: string };
  reset: () => void;
}>) {
  return (
    <div role="alert" className="space-y-3 p-4 text-sm">
      <p className="font-medium">Unable to open this panel.</p>
      <p className="text-muted-foreground">
        Please try again or close the panel.
      </p>
      <Button type="button" variant="outline" size="sm" onClick={reset}>
        Try again
      </Button>
    </div>
  );
}
