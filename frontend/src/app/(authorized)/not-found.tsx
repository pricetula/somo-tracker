"use client";

import Link from "next/link";
import { buttonVariants } from "@/components/ui/button";

export default function NotFound() {
  const linkClassName = buttonVariants({ variant: "link" });
  return (
    <div className="flex flex-col items-center justify-center h-[80vh]">
      <div className="text-lg font-mono font-bold">404</div>
      <h1 className="font-semibold">Page not found</h1>
      <p className="text-muted-foreground mt-2">
        The page you’re looking for doesn’t exist.
      </p>
      <Link href="/" className={linkClassName}>
        Back to dashboard
      </Link>
    </div>
  );
}
