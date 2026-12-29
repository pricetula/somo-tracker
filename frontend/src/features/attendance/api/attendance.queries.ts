import { listAttendance } from "./attendance.api";
import { attendanceKeys } from "./attendance.keys";

/**
 * attendanceOptions returns the canonical TanStack Query options for
 * attendance queries.
 */
export function attendanceOptions() {
  return {
    list: (params: {
      class_id?: string;
      student_id?: string;
      attendance_date?: string;
      start_date?: string;
      end_date?: string;
      academic_year_id?: string;
      limit?: number;
      offset?: number;
    }) => ({
      queryKey: [...attendanceKeys.list(), params],
      queryFn: () => listAttendance(params),
      staleTime: 5 * 60 * 1000,
    }),
  };
}
