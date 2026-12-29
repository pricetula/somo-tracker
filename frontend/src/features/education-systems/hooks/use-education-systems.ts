import { useQuery } from "@tanstack/react-query";
import { educationSystemOptions } from "../api/education-systems.queries";
import type { EducationSystem } from "../types/education-systems";

/**
 * useEducationSystems fetches all education systems via TanStack Query.
 */
export function useEducationSystems() {
  return useQuery<EducationSystem[], Error>(educationSystemOptions());
}
