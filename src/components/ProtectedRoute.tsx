import { type ReactElement } from "react";
import { Navigate, useLocation } from "react-router-dom";
import Forbidden403 from "./Forbidden403";
import { useAuth } from "../contexts/AuthContext";
import { normalizePortalRole, type PortalRole } from "../utils/roles";

type PropsType = {
  children: ReactElement;
  requireAdmin?: boolean;
  allowedRoles?: PortalRole[];
};

export default function ProtectedRoute({
  children,
  requireAdmin = false,
  allowedRoles,
}: PropsType) {
  const location = useLocation();
  const { user, isAuthenticated, isLoading } = useAuth();

  if (isLoading) {
    return (
      <div className="min-h-screen bg-gray-900 flex items-center justify-center">
        <div className="w-8 h-8 border-2 border-red-500 border-t-transparent rounded-full animate-spin" />
      </div>
    );
  }

  if (!isAuthenticated) {
    return <Navigate to="/login" replace state={{ from: location }} />;
  }

  const userRole = normalizePortalRole(user);
  const effectiveAllowed: PortalRole[] = allowedRoles ?? (requireAdmin ? ["ADMIN"] : ["ADMIN", "STAFF"]);

  if (!userRole || !effectiveAllowed.includes(userRole)) {
    return <Forbidden403 />;
  }

  return children;
}
