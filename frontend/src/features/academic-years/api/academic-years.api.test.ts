import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";

const mockFetch = vi.fn();
global.fetch = mockFetch as any;

function makeJsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "content-type": "application/json" },
  });
}

beforeEach(() => {
  vi.restoreAllMocks();
  mockFetch.mockClear();
  mockFetch.mockResolvedValue(
    makeJsonResponse(200, { academic_years: [], next_cursor: null, has_more: false }),
  );
});

afterEach(() => {
  delete process.env.API_URL;
});

import {
  listAcademicYears,
  getAcademicYear,
  getActiveAcademicYear,
  createAcademicYear,
  updateAcademicYear,
  lockAcademicYear,
  unlockAcademicYear,
} from "./academic-years.api";

describe("listAcademicYears", () => {
  it("fetches academic years with default params", async () => {
    await listAcademicYears({ cursor: null, limit: 20, sorting: [{ id: "start_date", desc: true }] });

    expect(mockFetch).toHaveBeenCalledTimes(1);
    const [url, init] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/academic-years?limit=20&offset=0&sort=start_date&order=desc");
    expect(init?.method).toBe("GET");
    expect(init?.credentials).toBe("include");
    expect(init?.cache).toBe("no-store");
  });

  it("includes cursor, search and filters in query string", async () => {
    await listAcademicYears({
      cursor: "cur-123",
      limit: 10,
      search: "2027",
      sorting: [{ id: "year_label", desc: false }],
      filters: { is_active: true },
    });

    const [url] = mockFetch.mock.calls[0];
    expect(String(url)).toContain("cursor=cur-123");
    expect(String(url)).toContain("limit=10");
    expect(String(url)).toContain("search=2027");
    expect(String(url)).toContain("sort=year_label");
    expect(String(url)).toContain("order=asc");
  });

  it("maps snake_case response to camelCase", async () => {
    mockFetch.mockResolvedValue(
      makeJsonResponse(200, {
        academic_years: [
          {
            id: "yr-1",
            school_id: "sch-1",
            year_label: "2027",
            start_date: "2027-09-01",
            end_date: "2028-06-30",
            is_active: true,
            is_locked: false,
            created_at: "2027-01-01T00:00:00Z",
            updated_at: "2027-01-02T00:00:00Z",
          },
        ],
        next_cursor: "cur-2",
        has_more: true,
      }),
    );

    const result = await listAcademicYears({
      cursor: null,
      limit: 20,
      sorting: [{ id: "start_date", desc: true }],
    });

    expect(result.data).toHaveLength(1);
    expect(result.data[0]).toEqual({
      id: "yr-1",
      school_id: "sch-1",
      year_label: "2027",
      start_date: "2027-09-01",
      end_date: "2028-06-30",
      is_active: true,
      is_locked: false,
      created_at: "2027-01-01T00:00:00Z",
      updated_at: "2027-01-02T00:00:00Z",
    });
    expect(result.nextCursor).toBe("cur-2");
    expect(result.hasMore).toBe(true);
  });

  it("throws when backend returns non-ok", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(500, { error: "server error" }));

    await expect(
      listAcademicYears({ cursor: null, limit: 20, sorting: [] }),
    ).rejects.toThrow("Failed to fetch academic years");
  });
});

describe("getAcademicYear", () => {
  it("fetches a single academic year by id", async () => {
    mockFetch.mockResolvedValue(
      makeJsonResponse(200, {
        id: "yr-1",
        school_id: "sch-1",
        year_label: "2027",
        start_date: "2027-09-01",
        end_date: "2028-06-30",
        is_active: true,
        is_locked: false,
        created_at: "2027-01-01T00:00:00Z",
        updated_at: "2027-01-02T00:00:00Z",
      }),
    );

    const result = await getAcademicYear("yr-1");

    expect(mockFetch).toHaveBeenCalledTimes(1);
    const [url, init] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/academic-years/yr-1");
    expect(init?.method).toBe("GET");
    expect(result.id).toBe("yr-1");
    expect(result.year_label).toBe("2027");
  });

  it("throws when year not found", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(404, { error: "not found" }));

    await expect(getAcademicYear("missing")).rejects.toThrow("Failed to fetch academic year");
  });
});

describe("getActiveAcademicYear", () => {
  it("returns the active year when found", async () => {
    mockFetch.mockResolvedValue(
      makeJsonResponse(200, {
        id: "yr-1",
        school_id: "sch-1",
        year_label: "2027",
        start_date: "2027-09-01",
        end_date: "2028-06-30",
        is_active: true,
        is_locked: false,
        created_at: "2027-01-01T00:00:00Z",
        updated_at: "2027-01-02T00:00:00Z",
      }),
    );

    const result = await getActiveAcademicYear();

    expect(mockFetch).toHaveBeenCalledTimes(1);
    const [url] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/academic-years/active");
    expect(result?.id).toBe("yr-1");
  });

  it("returns null when backend returns 404", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(404, { error: "not found" }));

    const result = await getActiveAcademicYear();
    expect(result).toBeNull();
  });

  it("throws on other errors", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(500, { error: "server error" }));

    await expect(getActiveAcademicYear()).rejects.toThrow("Failed to fetch active academic year");
  });
});

describe("createAcademicYear", () => {
  it("posts the year payload and returns the created year", async () => {
    mockFetch.mockResolvedValue(
      makeJsonResponse(201, {
        id: "yr-new",
        school_id: "sch-1",
        year_label: "2027",
        start_date: "2027-09-01",
        end_date: "2028-06-30",
        is_active: false,
        is_locked: false,
        created_at: "2027-01-01T00:00:00Z",
        updated_at: "2027-01-01T00:00:00Z",
      }),
    );

    const result = await createAcademicYear({
      year_label: "2027",
      start_date: "2027-09-01",
      end_date: "2028-06-30",
    });

    expect(mockFetch).toHaveBeenCalledTimes(1);
    const [url, init] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/academic-years");
    expect(init?.method).toBe("POST");
    expect(init?.headers?.["content-type"]).toBe("application/json");
    expect(JSON.parse(init?.body as string)).toEqual({
      year_label: "2027",
      start_date: "2027-09-01",
      end_date: "2028-06-30",
    });
    expect(result.id).toBe("yr-new");
  });

  it("throws when creation fails", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(400, { error: "invalid year" }));

    await expect(
      createAcademicYear({ year_label: "", start_date: "", end_date: "" }),
    ).rejects.toThrow("Failed to create academic year");
  });
});

describe("updateAcademicYear", () => {
  it("puts the update payload", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(200, { ok: true }));

    await updateAcademicYear("yr-1", { year_label: "2027-28" });

    const [url, init] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/academic-years/yr-1");
    expect(init?.method).toBe("PUT");
    expect(JSON.parse(init?.body as string)).toEqual({ year_label: "2027-28" });
  });

  it("throws on failure", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(500, { error: "server error" }));

    await expect(updateAcademicYear("yr-1", {})).rejects.toThrow("Failed to update academic year");
  });
});

describe("lockAcademicYear", () => {
  it("patches the lock endpoint", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(200, { ok: true }));

    await lockAcademicYear("yr-1");

    const [url, init] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/academic-years/yr-1/lock");
    expect(init?.method).toBe("PATCH");
  });

  it("throws on failure", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(500, { error: "server error" }));

    await expect(lockAcademicYear("yr-1")).rejects.toThrow("Failed to lock academic year");
  });
});

describe("unlockAcademicYear", () => {
  it("patches the unlock endpoint", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(200, { ok: true }));

    await unlockAcademicYear("yr-1");

    const [url, init] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/academic-years/yr-1/unlock");
    expect(init?.method).toBe("PATCH");
  });

  it("throws on failure", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(500, { error: "server error" }));

    await expect(unlockAcademicYear("yr-1")).rejects.toThrow("Failed to unlock academic year");
  });
});
