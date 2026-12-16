export { useRequestOTP } from "./hooks/use-request-otp";
export { useVerifyOTP } from "./hooks/use-verify-otp";
export { useOnboard } from "./hooks/use-onboard";
export { useSession } from "./hooks/use-session";
export { requestOTP, verifyOTP, onboard, getSession } from "./api/auth.api";
export { authKeys } from "./api/auth.keys";
export type {
  RequestOTPInput,
  RequestOTPResponse,
  VerifyOTPInput,
  VerifyOTPResponse,
  OnboardInput,
  OnboardResponse,
  AuthError,
} from "./types";
export type {
  RequestOTPFormValues,
  VerifyOTPFormValues,
} from "./schemas/otp.schema";
export type { OnboardFormValues } from "./schemas/onboard.schema";
export type { Session } from "@/lib/auth";
