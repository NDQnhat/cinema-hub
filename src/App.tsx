import React from 'react'
import { Route, Routes } from 'react-router-dom'
import ProtectedRoute from './components/ProtectedRoute'
import { AdminLayout } from './layout/AdminLayout'
import { MainLayout } from './layout/MainLayout'
import NotFoundPage from './components/NotFoundPage'
import Forbidden403 from './components/Forbidden403'
import AdminDashboard from './admin/Dashboard'
import LoginPage from './admin/pages/LoginPage'
import HomePage from './admin/pages/HomePage'

export default function App() {
  return (
    <Routes>
      <Route element={<MainLayout />}>
        <Route path="*" element={<NotFoundPage />} />

        <Route path="/403" element={<Forbidden403 />} />
      </Route>

      <Route path='/' element={<HomePage />}></Route>

      {/* Login Page */}
      <Route path="/login" element={<LoginPage />} />

      <Route path="/admin/*" element={
        <ProtectedRoute requireAdmin={true}>
          <AdminLayout />
        </ProtectedRoute>}>
        <Route path="*" element={<AdminDashboard />} />
      </Route>
    </Routes>
  )
}
