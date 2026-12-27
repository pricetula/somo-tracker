import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  listAttendance,
  recordAttendance,
  updateAttendance,
} from "../api/attendance.api";
import { attendanceKeys } from "../api/attendance.keys";

export function useAttendance(params: {
  class_id?: string;
  student_id?: string;
  attendance_date?: string;
  start_date?: string;
  end_date?: string;
  academic_year_id?: string;
  limit?: number;
  offset?: number;
}) {
  return useQuery({
    queryKey: [...attendanceKeys.list(), params],
    queryFn: () => listAttendance(params),
    staleTime: 5 * 60 * 1000,
  });
}

export function useRecordAttendance() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: Parameters<typeof recordAttendance>[0]) =>
      recordAttendance(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: attendanceKeys.list() });
    },
  });
}

export function useUpdateAttendance() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({
      id,
      input,
    }: {
      id: string;
      input: Parameters<typeof updateAttendance>[1];
    }) => updateAttendance(id, input),
    onSuccess: (_, { id }) => {
      queryClient.invalidateQueries({ queryKey: attendanceKeys.list() });
    },
  });
}
