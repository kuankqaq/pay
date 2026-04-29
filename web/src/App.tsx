import { useState } from 'react'
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import CheckoutPage from './pages/CheckoutPage'
import LoginPage from './pages/LoginPage'
import AdminLayout from './pages/AdminLayout'
import DashboardPage from './pages/DashboardPage'
import OrdersPage from './pages/OrdersPage'
import AuditLogPage from './pages/AuditLogPage'
import ManualAdjustPage from './pages/ManualAdjustPage'
import { LoginResult } from './api/admin'
import './admin.css'

function AdminEntry() {
  const [loggedIn, setLoggedIn] = useState<LoginResult | null>(null)

  if (!loggedIn) {
    return <LoginPage onLogin={setLoggedIn} />
  }

  return <Navigate to="/admin" replace />
}

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/checkout" element={<CheckoutPage />} />
        <Route path="/admin/login" element={<AdminEntry />} />
        <Route path="/admin" element={<AdminLayout />}>
          <Route index element={<DashboardPage />} />
          <Route path="orders" element={<OrdersPage />} />
          <Route path="audit" element={<AuditLogPage />} />
          <Route path="adjust" element={<ManualAdjustPage />} />
        </Route>
        <Route path="*" element={<Navigate to="/checkout" replace />} />
      </Routes>
    </BrowserRouter>
  )
}
