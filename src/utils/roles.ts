import type { User } from "../types/response_type/LoginResponseDto";

export type PortalRole = "ADMIN" | "STAFF";

export const normalizePortalRole = (user: User | null | undefined): PortalRole | null => {
  if (!user) return null;
  const rawRole = user.role ? user.role.trim().toUpperCase() : "";
  if (rawRole === "ADMIN" || rawRole === "ROLE_ADMIN") return "ADMIN";
  if (rawRole === "STAFF" || rawRole === "ROLE_STAFF") return "STAFF";
  if (user.roleId === 1) return "ADMIN";
  return null;
};

export const isAdminUser = (user: User | null | undefined): boolean =>
  normalizePortalRole(user) === "ADMIN";

export const isStaffUser = (user: User | null | undefined): boolean =>
  normalizePortalRole(user) === "STAFF";

export const isPortalUser = (user: User | null | undefined): boolean =>
  normalizePortalRole(user) !== null;

export const defaultPortalHome = (user: User | null | undefined): string =>
  isAdminUser(user) ? "/admin/dashboard" : "/staff/pos";
