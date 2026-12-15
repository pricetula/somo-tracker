import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";

vi.mock("next/server", () => ({
  NextResponse: {
    next: vi.fn(() => ({ status: 200 })),
    redirect: vi.fn((url: URL) => ({ status: 307, url })),
  },
}));

import { NextResponse } from "next/server";
import { proxy } from "./proxy";

const mockNextResponse = NextResponse as unknown as {
  next: ReturnType<typeof vi.fn>;
  redirect: ReturnType<typeof vi.fn>;
};

beforeEach(() => {
  vi.restoreAllMocks();
  mockNextResponse.next.mockClear();
  mockNextResponse.redirect.mockClear();
  process.env.SESSION_COOKIE_NAME = "session";
  process.env.APP_ENV = "development";
});

afterEach(() => {
  delete process.env.SESSION_COOKIE_NAME;
  delete process.env.APP_ENV;
});

function makeRequest(
  pathname: string,
  cookies: Record<string, string> = {},
  url: string = "http://localhost:3000" + pathname,
) {
  return {
    nextUrl: { pathname },
    url,
    cookies: {
      get: vi.fn((name: string) => {
        const value = cookies[name];
        return value !== undefined ? { value } : undefined;
      }),
    },
  } as any;
}

describe("proxy — redirect logic (cookie-based auth gate)", () => {
  it("no session, public route /login → next()", () => {
    const req = makeRequest("/login", {});
    proxy(req);
    expect(mockNextResponse.next).toHaveBeenCalledTimes(1);
    expect(mockNextResponse.redirect).not.toHaveBeenCalled();
  });

  it("no session, root / → redirect /login (not infinite)", () => {
    const req = makeRequest("/", {});
    proxy(req);
    expect(mockNextResponse.redirect).toHaveBeenCalledWith(
      expect.objectContaining({ pathname: "/login" }),
    );
    expect(mockNextResponse.next).not.toHaveBeenCalled();
  });

  it("has session, root / → next() (dashboard loads)", () => {
    const req = makeRequest("/", { session: "valid-token" });
    proxy(req);
    expect(mockNextResponse.next).toHaveBeenCalledTimes(1);
    expect(mockNextResponse.redirect).not.toHaveBeenCalled();
  });

  it("has session, /login → redirect / (already authed)", () => {
    const req = makeRequest("/login", { session: "valid-token" });
    proxy(req);
    expect(mockNextResponse.redirect).toHaveBeenCalledWith(
      expect.objectContaining({ pathname: "/" }),
    );
    expect(mockNextResponse.next).not.toHaveBeenCalled();
  });

  it("has session + needs_onboarding, root / → redirect /onboarding", () => {
    const req = makeRequest("/", {
      session: "valid-token",
      needs_onboarding: "true",
    });
    proxy(req);
    expect(mockNextResponse.redirect).toHaveBeenCalledWith(
      expect.objectContaining({ pathname: "/onboarding" }),
    );
  });

  it("has session + needs_onboarding, /onboarding → next()", () => {
    const req = makeRequest("/onboarding", {
      session: "valid-token",
      needs_onboarding: "true",
    });
    proxy(req);
    expect(mockNextResponse.next).toHaveBeenCalledTimes(1);
    expect(mockNextResponse.redirect).not.toHaveBeenCalled();
  });

  it("has session, /schools → next() (authorized page loads)", () => {
    const req = makeRequest("/schools", { session: "valid-token" });
    proxy(req);
    expect(mockNextResponse.next).toHaveBeenCalledTimes(1);
    expect(mockNextResponse.redirect).not.toHaveBeenCalled();
  });

  it("no session, /schools → redirect /login (unauthorized blocked)", () => {
    const req = makeRequest("/schools", {});
    proxy(req);
    expect(mockNextResponse.redirect).toHaveBeenCalledWith(
      expect.objectContaining({ pathname: "/login" }),
    );
  });

  it("redirect never points back to the same path (no infinite loop)", () => {
    // Visit / without session → redirect to /login (different path, not infinite)
    const req = makeRequest("/", {});
    proxy(req);
    const redirectUrl = mockNextResponse.redirect.mock.calls[0][0] as URL;
    expect(redirectUrl.pathname).not.toBe("/");

    // Visit /login with session → redirect to / (different path, not infinite)
    mockNextResponse.redirect.mockClear();
    const req2 = makeRequest("/login", { session: "valid-token" });
    proxy(req2);
    const redirectUrl2 = mockNextResponse.redirect.mock.calls[0][0] as URL;
    expect(redirectUrl2.pathname).not.toBe("/login");
  });
});
