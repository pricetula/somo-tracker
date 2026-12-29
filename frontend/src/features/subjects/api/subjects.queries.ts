import {
  listSystemSubjects,
  listSchoolSubjects,
  getSchoolSubject,
} from "./subjects.api";
import { subjectKeys } from "./subjects.keys";

/**
 * subjectOptions returns the canonical TanStack Query options for subject queries.
 */
export function subjectOptions() {
  return {
    system: {
      list: (educationSystemId: string) => ({
        queryKey: subjectKeys.system.list(educationSystemId),
        queryFn: () => listSystemSubjects(educationSystemId),
        enabled: !!educationSystemId,
        staleTime: 5 * 60 * 1000,
      }),
    },
    school: {
      list: (educationLevelId?: string) => ({
        queryKey: subjectKeys.school.list(educationLevelId),
        queryFn: () =>
          listSchoolSubjects({
            cursor: null,
            limit: 50,
            sorting: [],
            filters: educationLevelId ? { levelName: educationLevelId } : {},
          }).then((r) => r.data),
        staleTime: 2 * 60 * 1000,
      }),
      detail: (subjectId: string) => ({
        queryKey: subjectKeys.school.detail(subjectId),
        queryFn: () => getSchoolSubject(subjectId),
        enabled: !!subjectId,
        staleTime: 2 * 60 * 1000,
      }),
    },
  };
}
