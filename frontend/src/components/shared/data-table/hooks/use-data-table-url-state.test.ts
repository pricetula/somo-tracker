import { describe, it, expect } from "vitest";

import { readFromUrl } from "./use-data-table-url-state";

const params = (entries: [string, string][]) => {
  const searchParams = new URLSearchParams();
  for (const [key, value] of entries) {
    searchParams.append(key, value);
  }
  return searchParams;
};

describe("readFromUrl", () => {
  it("derives initial sorting from a blank URL", () => {
    const state = readFromUrl(params([]), [{ id: "name", desc: false }]);
    expect(state).toEqual({
      sorting: [{ id: "name", desc: false }],
      filters: {},
      search: "",
    });
  });

  it("parses repeated filter params into an array", () => {
    const state = readFromUrl(
      params([
        ["f_status", "active"],
        ["f_status", "inactive"],
      ]),
      [],
      {},
    );
    expect(state.filters).toEqual({ status: ["active", "inactive"] });
  });

  it("parses a single filter param as a string", () => {
    const state = readFromUrl(
      params([["f_status", "active"]]),
      [],
      {},
    );
    expect(state.filters).toEqual({ status: "active" });
  });

  it("parses sort and order", () => {
    const state = readFromUrl(
      params([["sort", "created_at"], ["order", "desc"]]),
      [],
    );
    expect(state.sorting).toEqual([{ id: "created_at", desc: true }]);
  });

  it("defaults to ascending when order is missing", () => {
    const state = readFromUrl(params([["sort", "name"]]), []);
    expect(state.sorting).toEqual([{ id: "name", desc: false }]);
  });

  it("falls back to initial sorting when no sort param present", () => {
    const state = readFromUrl(params([]), [{ id: "name", desc: false }]);
    expect(state.sorting).toEqual([{ id: "name", desc: false }]);
  });
});
