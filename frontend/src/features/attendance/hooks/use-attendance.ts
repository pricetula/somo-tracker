import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { recordAttendance, updateAttendance } from "../api/attendance.api";
import { attendanceOptions } from "../api/attendance.queries";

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
  return useQuery(attendanceOptions().list(params));
}

export function useRecordAttendance() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: Parameters<typeof recordAttendance>[0]) =>
      recordAttendance(input),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: attendanceOptions().list({}).queryKey,
      });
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
      queryClient.invalidateQueries({
        queryKey: attendanceOptions().list({}).queryKey,
      });
    },
  });
}
