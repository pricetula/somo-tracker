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
    makeJsonResponse(200, { academic_terms: [], next_cursor: null, has_more: false }),
  );
});

afterEach(() => {
  delete process.env.API_URL;
});

import {
  listAcademicTerms,
  getAcademicTerm,
  getActiveAcademicTerm,
  createAcademicTerm,
  updateAcademicTerm,
  lockAcademicTerm,
  unlockAcademicTerm,
} from "./academic-terms.api";

describe("listAcademicTerms", () => {
  it("fetches terms with yearId query param", async () => {
    await listAcademicTerms({
      yearId: "yr-1",
      cursor: null,
      limit: 20,
      sorting: [{ id: "sort_order", desc: false }],
    });

    expect(mockFetch).toHaveBeenCalledTimes(1);
    const [url, init] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/terms?yearId=yr-1&limit=20&offset=0&sort=sort_order&order=asc");
    expect(init?.method).toBe("GET");
    expect(init?.credentials).toBe("include");
  });

  it("maps snake_case response to camelCase", async () => {
    mockFetch.mockResolvedValue(
      makeJsonResponse(200, {
        academic_terms: [
          {
            id: "tm-1",
            school_id: "sch-1",
            academic_year_id: "yr-1",
            term_name: "Term 1",
            start_date: "2027-09-01",
            end_date: "2027-12-19",
            sort_order: 1,
            is_active: true,
            is_locked: false,
            created_at: "2027-01-01T00:00:00Z",
          },
        ],
        next_cursor: null,
        has_more: false,
      }),
    );

    const result = await listAcademicTerms({
      yearId: "yr-1",
      cursor: null,
      limit: 20,
      sorting: [{ id: "sort_order", desc: false }],
    });

    expect(result.data).toHaveLength(1);
    expect(result.data[0]).toEqual({
      id: "tm-1",
      school_id: "sch-1",
      academic_year_id: "yr-1",
      term_name: "Term 1",
      start_date: "2027-09-01",
      end_date: "2027-12-19",
      sort_order: 1,
      is_active: true,
      is_locked: false,
      created_at: "2027-01-01T00:00:00Z",
    });
  });

  it("throws when backend returns non-ok", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(500, { error: "server error" }));

    await expect(
      listAcademicTerms({ yearId: "yr-1", cursor: null, limit: 20, sorting: [] }),
    ).rejects.toThrow("Failed to fetch academic terms");
  });
});

describe("getAcademicTerm", () => {
  it("fetches a single term by id", async () => {
    mockFetch.mockResolvedValue(
      makeJsonResponse(200, {
        id: "tm-1",
        school_id: "sch-1",
        academic_year_id: "yr-1",
        term_name: "Term 1",
        start_date: "2027-09-01",
        end_date: "2027-12-19",
        sort_order: 1,
        is_active: true,
        is_locked: false,
        created_at: "2027-01-01T00:00:00Z",
      }),
    );

    const result = await getAcademicTerm("tm-1");

    const [url] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/terms/tm-1");
    expect(result.id).toBe("tm-1");
    expect(result.term_name).toBe("Term 1");
  });

  it("throws when term not found", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(404, { error: "not found" }));

    await expect(getAcademicTerm("missing")).rejects.toThrow("Failed to fetch academic term");
  });
});

describe("getActiveAcademicTerm", () => {
  it("fetches active term with yearId query param", async () => {
    mockFetch.mockResolvedValue(
      makeJsonResponse(200, {
        id: "tm-1",
        school_id: "sch-1",
        academic_year_id: "yr-1",
        term_name: "Term 1",
        start_date: "2027-09-01",
        end_date: "2027-12-19",
        sort_order: 1,
        is_active: true,
        is_locked: false,
        created_at: "2027-01-01T00:00:00Z",
      }),
    );

    const result = await getActiveAcademicTerm("yr-1");

    const [url] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/terms/current?yearId=yr-1");
    expect(result?.id).toBe("tm-1");
  });

  it("returns null when backend returns 404", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(404, { error: "not found" }));

    const result = await getActiveAcademicTerm("yr-1");
    expect(result).toBeNull();
  });
});

describe("createAcademicTerm", () => {
  it("posts the term payload with year_id", async () => {
    mockFetch.mockResolvedValue(
      makeJsonResponse(201, {
        id: "tm-new",
        school_id: "sch-1",
        academic_year_id: "yr-1",
        term_name: "Term 1",
        start_date: "2027-09-01",
        end_date: "2027-12-19",
        sort_order: 1,
        is_active: true,
        is_locked: false,
        created_at: "2027-01-01T00:00:00Z",
      }),
    );

    const result = await createAcademicTerm({
      year_id: "yr-1",
      term_name: "Term 1",
      start_date: "2027-09-01",
      end_date: "2027-12-19",
      sort_order: 1,
    });

    const [url, init] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/terms");
    expect(init?.method).toBe("POST");
    expect(JSON.parse(init?.body as string)).toEqual({
      year_id: "yr-1",
      term_name: "Term 1",
      start_date: "2027-09-01",
      end_date: "2027-12-19",
      sort_order: 1,
    });
    expect(result.id).toBe("tm-new");
  });

  it("throws on failure", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(400, { error: "invalid term" }));

    await expect(
      createAcademicTerm({ year_id: "", term_name: "", start_date: "", end_date: "", sort_order: 0 }),
    ).rejects.toThrow("Failed to create academic term");
  });
});

describe("updateAcademicTerm", () => {
  it("puts the update payload", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(200, { ok: true }));

    await updateAcademicTerm("tm-1", { term_name: "Fall Term" });

    const [url, init] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/terms/tm-1");
    expect(init?.method).toBe("PUT");
    expect(JSON.parse(init?.body as string)).toEqual({ term_name: "Fall Term" });
  });

  it("throws on failure", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(500, { error: "server error" }));

    await expect(updateAcademicTerm("tm-1", {})).rejects.toThrow("Failed to update academic term");
  });
});

describe("lockAcademicTerm", () => {
  it("patches the lock endpoint", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(200, { ok: true }));

    await lockAcademicTerm("tm-1");

    const [url, init] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/terms/tm-1/lock");
    expect(init?.method).toBe("PATCH");
  });

  it("throws on failure", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(500, { error: "server error" }));

    await expect(lockAcademicTerm("tm-1")).rejects.toThrow("Failed to lock academic term");
  });
});

describe("unlockAcademicTerm", () => {
  it("patches the unlock endpoint", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(200, { ok: true }));

    await unlockAcademicTerm("tm-1");

    const [url, init] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/terms/tm-1/unlock");
    expect(init?.method).toBe("PATCH");
  });

  it("throws on failure", async () => {
    mockFetch.mockResolvedValue(makeJsonResponse(500, { error: "server error" }));

    await expect(unlockAcademicTerm("tm-1")).rejects.toThrow("Failed to unlock academic term");
  });
});
