import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";

import { requestOTP } from "./auth.api";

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
    makeJsonResponse(200, { ok: true, message: "sent", challenge_id: "abc-123" }),
  );
});

afterEach(() => {
  delete process.env.API_URL;
});

describe("requestOTP", () => {
  it("posts email and turnstile token and maps the response to camelCase", async () => {
    const result = await requestOTP({
      email: "user@example.com",
      turnstileToken: "turnstile-token",
    });

    expect(mockFetch).toHaveBeenCalledTimes(1);
    const [url, init] = mockFetch.mock.calls[0];
    expect(String(url)).toBe("/api/auth/otp/request");
    expect(init?.method).toBe("POST");
    expect(init?.credentials).toBe("include");
    expect(init?.headers?.["Content-Type"]).toBe("application/json");
    expect(JSON.parse(init?.body as string)).toEqual({
      email: "user@example.com",
      turnstile_token: "turnstile-token",
    });

    expect(result).toEqual({
      ok: true,
      message: "sent",
      challengeId: "abc-123",
    });
  });

  it("throws a friendly error when the backend returns 400 (invalid email)", async () => {
    mockFetch.mockResolvedValue(
      makeJsonResponse(400, { code: "invalid_request", message: "invalid email address" }),
    );

    await expect(
      requestOTP({ email: "not-an-email", turnstileToken: "token" }),
    ).rejects.toThrow("invalid email address");
  });

  it("throws a verification-failed error when the backend returns 403 (turnstile)", async () => {
    mockFetch.mockResolvedValue(
      makeJsonResponse(403, { code: "forbidden", message: "turnstile verification failed" }),
    );

    await expect(
      requestOTP({ email: "user@example.com", turnstileToken: "bad-token" }),
    ).rejects.toThrow("Verification failed. Please try again.");
  });

  it("throws a service-unavailable error when the backend returns 502", async () => {
    mockFetch.mockResolvedValue(
      makeJsonResponse(502, { code: "bad_gateway", message: "turnstile verification unavailable" }),
    );

    await expect(
      requestOTP({ email: "user@example.com", turnstileToken: "token" }),
    ).rejects.toThrow("Service temporarily unavailable. Please try again later.");
  });

  it("throws a generic error for other non-ok responses", async () => {
    mockFetch.mockResolvedValue(
      makeJsonResponse(429, { code: "rate_limited", message: "daily OTP limit exceeded" }),
    );

    await expect(
      requestOTP({ email: "user@example.com", turnstileToken: "token" }),
    ).rejects.toThrow("daily OTP limit exceeded");
  });
});
