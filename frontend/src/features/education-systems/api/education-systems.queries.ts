import { listEducationSystems } from "./education-systems.api";
import { educationSystemKeys } from "./education-systems.keys";

/**
 * educationSystemOptions returns the canonical TanStack Query options for the
 * education systems list query.
 */
export function educationSystemOptions() {
  return {
    queryKey: educationSystemKeys.list(),
    queryFn: listEducationSystems,
    staleTime: 5 * 60 * 1000,
  };
}
