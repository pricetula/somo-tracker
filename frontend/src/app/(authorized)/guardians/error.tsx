"use client";

import { Button } from "@/components/ui/button";

export default function GuardiansError({
  error,
  reset,
}: Readonly<{
  error: Error & { digest?: string };
  reset: () => void;
}>) {
  return (
    <div role="alert" className="space-y-3 p-4 text-sm">
      <p className="font-medium">Unable to load guardians.</p>
      <p className="text-muted-foreground">{error.message}</p>
      <Button type="button" variant="outline" size="sm" onClick={reset}>
        Try again
      </Button>
    </div>
  );
}
