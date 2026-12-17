import type {
  OnboardInput,
  OnboardResponse,
  OnboardResponseBody,
  RequestOTPInput,
  RequestOTPResponse,
  User,
  VerifyOTPInput,
  VerifyOTPResponse,
} from "../types";
import type {
  OnboardRequestBody,
  RequestOTPResponseBody,
  VerifyOTPResponseBody,
} from "../types/generated";
import type { Session } from "@/lib/auth";

/**
 * getSession fetches the current session from the BFF proxy route
 * /api/auth/session. The BFF route forwards the request to the Go backend
 * with the session cookie, so the client does not need to manage cookies
 * directly.
 */
export async function getSession(): Promise<Session> {
  const res = await fetch("/api/auth/session", {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    return { authenticated: false, needsOnboarding: false };
  }

  return (await res.json()) as Session;
}

/**
 * requestOTP forwards the OTP request (email + Turnstile token) to the
 * Go backend via the BFF proxy route /api/auth/otp/request.
 * Uses client-side fetch with credentials: include so the browser sends
 * cookies (session, needs_onboarding) to the BFF route handler.
 *
 * The raw backend response uses snake_case keys (per the generated OpenAPI
 * contract). We map to camelCase for the frontend-facing type.
 */
export async function requestOTP(input: RequestOTPInput): Promise<RequestOTPResponse> {
  const res = await fetch("/api/auth/otp/request", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify({
      email: input.email,
      turnstile_token: input.turnstileToken,
    }),
  });

  if (!res.ok) {
    const body = (await res.json().catch(() => ({}))) as { message?: string };
    const status = res.status;

    if (status === 403) {
      throw new Error("Verification failed. Please try again.");
    }
    if (status === 502) {
      throw new Error("Service temporarily unavailable. Please try again later.");
    }
    throw new Error(body.message || "Failed to send code. Please try again.");
  }

  const raw = (await res.json()) as RequestOTPResponseBody;
  return {
    ok: raw.ok ?? false,
    message: raw.message ?? "",
    challengeId: raw.challenge_id ?? "",
  };
}

/**
 * verifyOTP forwards the OTP verification (challenge_id + code) to the
 * Go backend via the BFF proxy route /api/auth/otp/verify.
 * Uses client-side fetch with credentials: include.
 *
 * The raw backend response uses snake_case keys (per the generated OpenAPI
 * contract). We map to camelCase for the frontend-facing type.
 */
export async function verifyOTP(input: VerifyOTPInput): Promise<VerifyOTPResponse> {
  const res = await fetch("/api/auth/otp/verify", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify({
      challenge_id: input.challengeId,
      code: input.code,
    }),
  });

  if (!res.ok) {
    const body = (await res.json().catch(() => ({}))) as { message?: string };
    throw new Error(body.message || "Invalid code. Please try again.");
  }

  const raw = (await res.json()) as VerifyOTPResponseBody;
  return {
    ok: raw.ok ?? false,
    message: raw.message ?? "",
    needsOnboarding: raw.needs_onboarding ?? false,
  };
}

/**
 * onboard completes organization onboarding and upgrades the session from
 * temporary to full. Requires a valid temporary session cookie (set by the
 * backend during OTP verification).
 *
 * The raw backend response uses snake_case keys (per the generated OpenAPI
 * contract). We map to camelCase for the frontend-facing type.
 */
export async function onboard(input: OnboardInput): Promise<OnboardResponse> {
  const res = await fetch("/api/auth/onboard", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify({
      organization_name: input.organizationName,
      school_name: input.schoolName,
      user_name: input.userName,
      country_id: input.countryId,
      education_system_id: input.educationSystemId,
    }),
  });

  if (!res.ok) {
    const body = (await res.json().catch(() => ({}))) as { message?: string };
    throw new Error(body.message || "Failed to complete onboarding. Please try again.");
  }

  const raw = (await res.json()) as OnboardResponseBody;
  return {
    ok: raw.ok ?? false,
    message: raw.message ?? "",
    needsOnboarding: raw.needs_onboarding ?? false,
  };
}

/**
 * getCurrentUser fetches the authenticated user's profile details from
 * /api/auth/me. Returns null if the user is not authenticated.
 */
export async function getCurrentUser(): Promise<User | null> {
  const res = await fetch("/api/auth/me", {
    method: "GET",
    credentials: "include",
    cache: "no-store",
  });

  if (!res.ok) {
    return null;
  }

  const data = (await res.json()) as { ok: boolean; id: string; email: string; name: string | null; status: string };
  if (!data.ok) {
    return null;
  }

  return {
    id: data.id,
    email: data.email,
    name: data.name,
    status: data.status,
  };
}
