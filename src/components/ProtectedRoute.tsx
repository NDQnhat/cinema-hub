import { type ReactElement } from "react";
import { Navigate, useLocation } from "react-router-dom";

type PropsType = {
  children: ReactElement;
  requireAdmin: boolean;
};

export default function ProtectedRoute({ children, requireAdmin }: PropsType) {
  const location = useLocation();
  const isAuthed = !!localStorage.getItem("accessToken");

  void requireAdmin;

  if (!isAuthed) {
    return <Navigate to="/login" replace state={{ from: location }} />;
  }

  return children;
}
