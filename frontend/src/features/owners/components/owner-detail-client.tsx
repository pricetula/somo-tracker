"use client";

import { useOwner } from "../hooks/use-owners";
import { OwnerDetailSheet } from "./owner-detail-sheet";

interface OwnerDetailClientProps {
  id: string;
}

export function OwnerDetailClient({ id }: OwnerDetailClientProps) {
  const { data: owner, isLoading, error } = useOwner(id);

  if (isLoading) {
    return (
      <div className="flex h-full items-center justify-center">
        Loading owner details…
      </div>
    );
  }

  if (error || !owner) {
    return (
      <div className="flex flex-col items-center justify-center text-center p-10">
        <h2 className="text-lg font-semibold">Owner not found</h2>
        <p className="text-muted-foreground mt-2">
          The owner you requested could not be found.
        </p>
      </div>
    );
  }

  return <OwnerDetailSheet owner={owner} />;
}
