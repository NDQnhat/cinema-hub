import React from 'react'
import { Route, Routes } from 'react-router-dom'
import ProtectedRoute from './components/ProtectedRoute'
import { AdminLayout } from './layout/AdminLayout'
import { MainLayout } from './layout/MainLayout'
import NotFoundPage from './components/NotFoundPage'
import Forbidden403 from './components/Forbidden403'
import AdminDashboard from './admin/Dashboard'

export default function App() {
  return (
    <Routes>
      <Route element={<MainLayout />}>
        {/* 404 Not Found - must be last */}
        <Route path="*" element={<NotFoundPage />} />

        {/* 403 Access denied */}
        <Route path="/403" element={<Forbidden403 />} />
      </Route>

      <Route path="/admin/*" element={
        <ProtectedRoute requireAdmin={true}>
          <AdminLayout />
        </ProtectedRoute>}>
        <Route path="*" element={<AdminDashboard />} />
      </Route>
    </Routes>
  )
}
