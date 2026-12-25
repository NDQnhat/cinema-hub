import { Navigate, Route, Routes } from 'react-router-dom';
import ProtectedRoute from './components/ProtectedRoute';
import { AdminLayout } from './layout/AdminLayout';
import { MainLayout } from './layout/MainLayout';
import NotFoundPage from './components/NotFoundPage';
import Forbidden403 from './components/Forbidden403';
import AdminDashboard from './admin/Dashboard';
import LoginPage from './admin/pages/LoginPage';
import { useAuth } from './contexts/AuthContext';
import { defaultPortalHome } from './utils/roles';

function RootRedirect() {
  const { user, isAuthenticated, isLoading } = useAuth();

  if (isLoading) {
    return (
      <div className="min-h-screen bg-gray-900 flex items-center justify-center">
        <div className="w-8 h-8 border-2 border-red-500 border-t-transparent rounded-full animate-spin" />
      </div>
    );
  }

  return <Navigate to={isAuthenticated ? defaultPortalHome(user) : "/login"} replace />;
}

export default function App() {
  return (
    <Routes>
      <Route element={<MainLayout />}>
        <Route path="*" element={<NotFoundPage />} />
        <Route path="/403" element={<Forbidden403 />} />
      </Route>

      <Route path="/" element={<RootRedirect />} />

      {/* Login Page */}
      <Route path="/login" element={<LoginPage />} />
      <Route path="/revenue" element={<Navigate to="/admin/revenue" replace />} />

      <Route
        path="/admin/*"
        element={
          <ProtectedRoute allowedRoles={["ADMIN"]}>
            <AdminLayout />
          </ProtectedRoute>
        }
      >
        <Route path="*" element={<AdminDashboard mode="admin" />} />
      </Route>

      <Route
        path="/staff/*"
        element={
          <ProtectedRoute allowedRoles={["ADMIN", "STAFF"]}>
            <AdminLayout />
          </ProtectedRoute>
        }
      >
        <Route path="*" element={<AdminDashboard mode="staff" />} />
      </Route>
    </Routes>
  );
}
