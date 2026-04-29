import { BrowserRouter, Navigate, Route, Routes, useNavigate } from 'react-router-dom'
import CheckoutPage from './pages/CheckoutPage'
import LoginPage from './pages/LoginPage'
import AdminLayout from './pages/AdminLayout'
import DashboardPage from './pages/DashboardPage'
import OrdersPage from './pages/OrdersPage'
import AuditLogPage from './pages/AuditLogPage'
import ManualAdjustPage from './pages/ManualAdjustPage'
import MerchantAppsPage from './pages/MerchantAppsPage'
import UserLoginPage from './pages/UserLoginPage'
import UserRegisterPage from './pages/UserRegisterPage'
import UserLayout from './pages/UserLayout'
import UserDashboardPage from './pages/UserDashboardPage'
import UserTransfersPage from './pages/UserTransfersPage'
import './admin.css'

function AdminLoginEntry() {
  const navigate = useNavigate()
  return <LoginPage onLogin={() => navigate('/admin', { replace: true })} />
}

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/checkout" element={<CheckoutPage />} />

        <Route path="/admin/login" element={<AdminLoginEntry />} />
        <Route path="/admin" element={<AdminLayout />}>
          <Route index element={<DashboardPage />} />
          <Route path="orders" element={<OrdersPage />} />
          <Route path="audit" element={<AuditLogPage />} />
          <Route path="adjust" element={<ManualAdjustPage />} />
          <Route path="apps" element={<MerchantAppsPage />} />
        </Route>

        <Route path="/user/login" element={<UserLoginPage />} />
        <Route path="/user/register" element={<UserRegisterPage />} />
        <Route path="/user" element={<UserLayout />}>
          <Route path="dashboard" element={<UserDashboardPage />} />
          <Route path="transfers" element={<UserTransfersPage />} />
          <Route index element={<Navigate to="/user/dashboard" replace />} />
        </Route>

        <Route path="*" element={<Navigate to="/checkout" replace />} />
      </Routes>
    </BrowserRouter>
  )
}
