export type UserRole = "viewer" | "teacher" | "admin" | "owner";
export type UserStatus = "ACTIVE" | "SUSPENDED" | "REVOKED";

export type User = {
  id: string;
  email: string;
  name: string;
  status: UserStatus;
  role?: UserRole;
  created_at: string;
  email_verified: boolean;
};
