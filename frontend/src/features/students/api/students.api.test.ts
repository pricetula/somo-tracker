import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";

import { listStudents, deleteStudents, enrollStudents, createStudent, type Student } from "./students.api";

const mockFetch = vi.fn();
global.fetch = mockFetch as any;

const makePage = (overrides: Partial<{
  students: Student[];
}> = {}) => {
  const students: Student[] = overrides.students ?? [
    { id: "std_001", admission_number: "ADM-001", full_name: "Ashley Example", status: "active", created_at: "2026-01-01T00:00:00Z", updated_at: "2026-01-01T00:00:00Z" },
    { id: "std_002", admission_number: "ADM-002", full_name: "Benny Testwood", status: "active", created_at: "2026-01-02T00:00:00Z", updated_at: "2026-01-02T00:00:00Z" },
  ];
  return {
    students,
  };
};

beforeEach(() => {
  mockFetch.mockClear();
  mockFetch.mockResolvedValue(new Response(JSON.stringify(makePage()), {
    status: 200,
    headers: { "content-type": "application/json" },
  }));
});

afterEach(() => {
  vi.restoreAllMocks();
});

describe("listStudents", () => {
  it("fetches the first page with default params", async () => {
    await listStudents({ cursor: null, limit: 50, sorting: [], filters: {} });

    expect(mockFetch).toHaveBeenCalledTimes(1);
    const [url] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/students?limit=50&offset=0");
  });

  it("passes cursor, search, sorting and filters as query params", async () => {
    await listStudents({
      cursor: "abc",
      limit: 20,
      search: "ashley",
      sorting: [{ id: "created_at", desc: true }],
      filters: {},
    });

    const [url] = mockFetch.mock.calls[0];
    const u = new URL(String(url), "http://localhost");
    expect(u.searchParams.get("limit")).toBe("20");
    expect(u.searchParams.get("cursor")).toBe("abc");
    expect(u.searchParams.get("search")).toBe("ashley");
    expect(u.searchParams.get("sort")).toBe("created_at");
    expect(u.searchParams.get("order")).toBe("desc");
  });

  it("maps the response to DataTablePage shape", async () => {
    mockFetch.mockResolvedValueOnce(new Response(JSON.stringify(makePage()), {
      status: 200,
      headers: { "content-type": "application/json" },
    }));

    const result = await listStudents({ cursor: null, limit: 50, sorting: [], filters: {} });

    expect(result.data).toHaveLength(2);
    expect(result.data[0].id).toBe("std_001");
    expect(result.data[0].full_name).toBe("Ashley Example");
    expect(result.hasMore).toBe(false);
  });

  it("throws on non-ok response", async () => {
    mockFetch.mockResolvedValueOnce(new Response("error", { status: 500 }));

    await expect(listStudents({ cursor: null, limit: 50, sorting: [], filters: {} })).rejects.toThrow(
      "Failed to fetch students",
    );
  });
});

describe("deleteStudents", () => {
  it("posts student_ids and returns mapped bulk delete result", async () => {
    mockFetch.mockResolvedValueOnce(new Response(JSON.stringify({
      deleted_ids: ["std_001"],
      failed: [{ id: "std_003", code: "NOT_FOUND", message: "student not found or not accessible" }],
    }), {
      status: 200,
      headers: { "content-type": "application/json" },
    }));

    const result = await deleteStudents(["std_001", "std_003"]);

    expect(mockFetch).toHaveBeenCalledTimes(1);
    const [url, init] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/students/bulk-delete");
    expect(init?.method).toBe("POST");
    expect(JSON.parse(init?.body as string)).toEqual({ student_ids: ["std_001", "std_003"] });
    expect(result.deletedIds).toEqual(["std_001"]);
    expect(result.failed).toHaveLength(1);
    expect(result.failed[0].code).toBe("NOT_FOUND");
  });

  it("throws on non-ok response", async () => {
    mockFetch.mockResolvedValueOnce(new Response("error", { status: 500 }));
    await expect(deleteStudents(["std_001"])).rejects.toThrow("Failed to delete students");
  });
});

describe("enrollStudents", () => {
  it("posts enroll request and returns mapped result", async () => {
    mockFetch.mockResolvedValueOnce(new Response(JSON.stringify({
      enrolled_ids: ["std_001", "std_002"],
      failed: [{ id: "std_003", code: "ACTIVE_ENROLLMENT_EXISTS", message: "student already has an active enrollment for this academic year" }],
    }), {
      status: 200,
      headers: { "content-type": "application/json" },
    }));

    const result = await enrollStudents({
      studentIds: ["std_001", "std_002", "std_003"],
      classId: "cls_001",
      academicYearId: "yr_001",
    });

    expect(mockFetch).toHaveBeenCalledTimes(1);
    const [url, init] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/students/enroll");
    expect(init?.method).toBe("POST");
    expect(JSON.parse(init?.body as string)).toEqual({
      student_ids: ["std_001", "std_002", "std_003"],
      class_id: "cls_001",
      academic_year_id: "yr_001",
    });
    expect(result.enrolledIds).toEqual(["std_001", "std_002"]);
    expect(result.failed).toHaveLength(1);
    expect(result.failed[0].code).toBe("ACTIVE_ENROLLMENT_EXISTS");
  });

  it("throws on non-ok response", async () => {
    mockFetch.mockResolvedValueOnce(new Response("error", { status: 500 }));
    await expect(enrollStudents({
      studentIds: ["std_001"],
      classId: "cls_001",
      academicYearId: "yr_001",
    })).rejects.toThrow("Failed to enroll students");
  });
});

describe("createStudent", () => {
  it("posts create request and returns the response", async () => {
    mockFetch.mockResolvedValueOnce(new Response(JSON.stringify({
      id: "std_003",
      admission_number: "ADM-003",
      full_name: "Charlie Student",
      date_of_birth: "2010-05-15",
      created_at: "2026-01-03T00:00:00Z",
      updated_at: "2026-01-03T00:00:00Z",
    }), {
      status: 201,
      headers: { "content-type": "application/json" },
    }));

    const result = await createStudent({
      admission_number: "ADM-003",
      full_name: "Charlie Student",
      date_of_birth: "2010-05-15",
    });

    expect(mockFetch).toHaveBeenCalledTimes(1);
    const [url, init] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/students");
    expect(init?.method).toBe("POST");
    expect(JSON.parse(init?.body as string)).toEqual({
      admission_number: "ADM-003",
      full_name: "Charlie Student",
      date_of_birth: "2010-05-15",
    });
    expect(result.id).toBe("std_003");
    expect(result.admission_number).toBe("ADM-003");
  });

  it("throws on non-ok response", async () => {
    mockFetch.mockResolvedValueOnce(new Response("error", { status: 400 }));
    await expect(createStudent({
      admission_number: "ADM-001",
      full_name: "Duplicate",
    })).rejects.toThrow("Failed to create student");
  });
});
