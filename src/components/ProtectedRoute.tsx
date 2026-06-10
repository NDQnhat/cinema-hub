import { type ReactElement } from "react";
import { Navigate, useLocation } from "react-router-dom";
import Forbidden403 from "./Forbidden403";
import { useAuth } from "../contexts/AuthContext";

type PropsType = {
  children: ReactElement;
  requireAdmin: boolean;
};

const isAdminUser = (user: ReturnType<typeof useAuth>["user"]) => {
  if (!user) return false;
  if (user.role && ["ADMIN", "ROLE_ADMIN"].includes(user.role.toUpperCase())) return true;
  if (user.roleId == null) return true;
  return user.roleId === 1;
};

export default function ProtectedRoute({ children, requireAdmin }: PropsType) {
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

  if (requireAdmin && !isAdminUser(user)) {
    return <Forbidden403 />;
  }

  return children;
}
