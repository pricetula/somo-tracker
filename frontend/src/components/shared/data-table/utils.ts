export { cn } from "@/lib/utils";

/**
 * Returns a user-safe error message. Raw Error messages may contain internal
 * stack traces, database details, or other implementation details that should
 * not be surfaced to end users.
 */
export function getErrorMessage(error: unknown): string {
  if (error instanceof Error) {
    // Common safe messages; anything else is genericised.
    const safe = [
      "Failed to load records.",
      "Failed to delete records.",
      "Network error.",
      "Unauthorized.",
      "Forbidden.",
      "Not found.",
    ];
    if (safe.includes(error.message)) {
      return error.message;
    }
    return "An unexpected error occurred.";
  }
  if (typeof error === "string") {
    return error;
  }
  return "An unexpected error occurred.";
}


