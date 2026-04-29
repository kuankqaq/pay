import { useState, useEffect } from 'react'
import { useNavigate, useLocation, Outlet } from 'react-router-dom'
import { getCurrentUser, logout, AdminUser } from '../api/admin'

export default function AdminLayout() {
  const [user, setUser] = useState<AdminUser | null>(null)
  const navigate = useNavigate()
  const location = useLocation()

  useEffect(() => {
    getCurrentUser().then(setUser).catch(() => navigate('/admin/login', { replace: true }))
  }, [navigate])

  const handleLogout = async () => {
    try { await logout() } catch {}
    navigate('/admin/login', { replace: true })
  }

  if (!user) return <div className="page-loading">Loading...</div>

  const roleLabel = user.role === 'super_admin' ? '超级管理员' : user.role === 'operator' ? '运营人员' : '只读账号'
  const active = (path: string) => location.pathname === path

  return (
    <div className="admin-layout">
      <aside className="sidebar">
        <div className="sidebar-header"><h2>积分支付平台</h2></div>
        <div className="sidebar-user"><strong>{user.username}</strong>{roleLabel}</div>
        <nav className="sidebar-nav">
          <button className={`sidebar-link ${active('/admin') ? 'active' : ''}`} onClick={() => navigate('/admin')}>运营看板</button>
          <button className={`sidebar-link ${active('/admin/orders') ? 'active' : ''}`} onClick={() => navigate('/admin/orders')}>订单查询</button>
          {(user.role === 'super_admin' || user.role === 'operator') && (
            <button className={`sidebar-link ${active('/admin/audit') ? 'active' : ''}`} onClick={() => navigate('/admin/audit')}>审计日志</button>
          )}
          {(user.role === 'super_admin' || user.role === 'operator') && (
            <button className={`sidebar-link ${active('/admin/apps') ? 'active' : ''}`} onClick={() => navigate('/admin/apps')}>商户应用</button>
          )}
          {user.role === 'super_admin' && (
            <button className={`sidebar-link ${active('/admin/adjust') ? 'active' : ''}`} onClick={() => navigate('/admin/adjust')}>手工调账</button>
          )}
        </nav>
        <div className="sidebar-footer"><button className="sidebar-link" onClick={handleLogout}>退出登录</button></div>
      </aside>
      <main className="main-content"><Outlet /></main>
    </div>
  )
}

